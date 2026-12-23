// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

// gapic.go runs protoc-gen-typescript_gapic, Google's GAPIC generator for
// TypeScript, as a subprocess, once per proto package with a selected
// service, and keeps the clients it writes in src/internal/gapic/<name>/:
// the SDK's facade constructs them and calls through them; SDK users never
// import them.
//
// Why a subprocess with a constructed CodeGeneratorRequest, rather than a
// second plugin entry in buf.gen.yaml: GAPIC TypeScript writes a whole npm
// package per run (src/v1/…, package.json, README, tests, samples, webpack
// config) laid out for one proto package, so two packages' runs collide in
// src/v1; and the facade must know what GAPIC produced (each service's
// client class, its inner call names, which methods it pages), which only
// the orchestrating plugin sees.
//
// GAPIC is shown only the package's selected services (it reads every
// service of the request), each with a google.api.default_host
// (GAPIC requires one; a service without gets the client's host).
//
// Of GAPIC's output only the clients (<service>_client.ts) and their retry
// configuration (<service>_client_config.json) are kept, of the selected
// services only. They are kept as GAPIC writes them except for these
// changes, each checked (generation fails if GAPIC's output no longer has
// the line):
//
//   - Google's license header becomes the SDK's;
//   - the path of the protobuf.js descriptors moves from ../../protos/ to
//     ../ (src/internal/gapic/protos.json, which protoc-gen-sdk writes
//     from the descriptors instead of GAPIC's compileProtos build step);
//   - the path of package.json (read for the client's version header)
//     gains the two directories the move adds.

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/sdk/plugin/ir"
)

// gapicPackage is the GAPIC output of one proto package with a selected
// service.
type gapicPackage struct {
	// ProtoPackage is the proto package; Name its directory under
	// src/internal/gapic ("shop").
	ProtoPackage string
	Name         string
	// Files are the proto files GAPIC generates from: those declaring the
	// package's selected services.
	Files []string
	// Clients maps a selected service's simple name to GAPIC's client.
	Clients map[string]*gapicClient
}

// gapicClient is one GAPIC client class.
type gapicClient struct {
	// Class is its name ("ShelfServiceClient"), File its module path from
	// src/ without extension ("internal/gapic/shop/shelf_service_client").
	Class string
	File  string
	// Calls maps an RPC name to its innerApiCalls key ("createShelf").
	Calls map[string]string
	// Paged are the RPCs GAPIC pages, by RPC name.
	Paged map[string]bool
}

var versionSeg = regexp.MustCompile(`^v\d+`)

// runGAPIC generates one package's GAPIC clients.
func (g *gen) runGAPIC(p *gapicPackage) ([]genFile, error) {
	req := proto.Clone(g.in.Request).(*pluginpb.CodeGeneratorRequest)
	req.FileToGenerate = append([]string(nil), p.Files...)
	g.trimServices(req, p)
	params := []string{"package-name=" + g.tsCfg.Package}
	if sc := g.tsCfg.GAPIC.ServiceConfig; sc != "" {
		if !filepath.IsAbs(sc) {
			sc = filepath.Join(g.cfg.Dir, sc)
		}
		params = append(params, "grpc-service-config="+sc)
	}
	req.Parameter = proto.String(strings.Join(params, ","))
	in, err := proto.Marshal(req)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(g.gapicPlugin)
	cmd.Stdin = bytes.NewReader(in)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("sdk: typescript: GAPIC (%s) on %s: %v\n%s", g.gapicPlugin, p.ProtoPackage, err, stderr.String())
	}
	resp := &pluginpb.CodeGeneratorResponse{}
	if err := proto.Unmarshal(stdout.Bytes(), resp); err != nil {
		return nil, fmt.Errorf("sdk: typescript: GAPIC response: %w", err)
	}
	if resp.Error != nil {
		return nil, fmt.Errorf("sdk: typescript: GAPIC on %s: %s", p.ProtoPackage, resp.GetError())
	}
	written := map[string]string{}
	var last string
	for _, f := range resp.File {
		if f.GetInsertionPoint() != "" {
			return nil, fmt.Errorf("sdk: typescript: GAPIC wrote to insertion point %s of %s, which protoc-gen-sdk does not support", f.GetInsertionPoint(), f.GetName())
		}
		if f.GetName() == "" && last != "" {
			written[last] += f.GetContent()
			continue
		}
		last = f.GetName()
		written[last] = f.GetContent()
	}
	if dump := os.Getenv("PROTOC_GEN_SDK_DUMP_GAPIC"); dump != "" {
		for name, content := range written {
			dst := filepath.Join(dump, p.Name, name)
			_ = os.MkdirAll(filepath.Dir(dst), 0o755)
			_ = os.WriteFile(dst, []byte(content), 0o644)
		}
	}
	var out []genFile
	for _, s := range g.services(p) {
		base := ir.Snake(s.ProtoName) + "_client"
		src, cfgName := "", ""
		for name := range written {
			if path.Base(name) == base+".ts" && strings.HasPrefix(name, "src/") {
				src = name
				cfgName = strings.TrimSuffix(name, ".ts") + "_config.json"
			}
		}
		if src == "" {
			return nil, fmt.Errorf("sdk: typescript: GAPIC wrote no %s.ts for %s (its output for %s: %s)", base, s.Proto, p.ProtoPackage, strings.Join(sortedKeys(written), ", "))
		}
		code, err := g.rewriteClient(src, written[src])
		if err != nil {
			return nil, err
		}
		c, err := readClient(s, code)
		if err != nil {
			return nil, err
		}
		c.File = "internal/gapic/" + p.Name + "/" + base
		p.Clients[s.ProtoName] = c
		out = append(out, genFile{path: "src/" + c.File + ".ts", content: []byte(code)})
		conf, ok := written[cfgName]
		if !ok {
			return nil, fmt.Errorf("sdk: typescript: GAPIC wrote no %s for %s", cfgName, s.Proto)
		}
		out = append(out, genFile{path: "src/" + c.File + "_config.json", content: []byte(conf)})
	}
	return out, nil
}
