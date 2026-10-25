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
	"sort"
	"strings"

	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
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

// shortNames gives every proto package a short directory name: its last
// non-version element, widened with earlier elements when two packages
// would share one.
func shortNames(pkgs []string) map[string]string {
	sort.Strings(pkgs)
	out := map[string]string{}
	taken := map[string]bool{}
	for _, pp := range pkgs {
		segs := strings.Split(pp, ".")
		if n := len(segs); n > 1 && versionSeg.MatchString(segs[n-1]) {
			segs = segs[:n-1]
		}
		name := ""
		for i := len(segs) - 1; i >= 0; i-- {
			name = strings.ToLower(strings.ReplaceAll(segs[i], "_", "")) + name
			if !taken[name] {
				break
			}
		}
		taken[name] = true
		out[pp] = name
	}
	return out
}

func (g *gen) gapicPackages() []*gapicPackage {
	var pkgs []string
	byProto := map[string]*gapicPackage{}
	for _, s := range g.api.Services {
		if byProto[s.Package] == nil {
			byProto[s.Package] = &gapicPackage{ProtoPackage: s.Package, Clients: map[string]*gapicClient{}}
			pkgs = append(pkgs, s.Package)
		}
		p := byProto[s.Package]
		if !contains(p.Files, s.File) {
			p.Files = append(p.Files, s.File)
		}
	}
	names := shortNames(append([]string(nil), pkgs...))
	var out []*gapicPackage
	for _, pp := range pkgs {
		p := byProto[pp]
		p.Name = names[pp]
		sort.Strings(p.Files)
		out = append(out, p)
	}
	return out
}

// services are the selected services of a package, by simple name.
func (g *gen) services(p *gapicPackage) []*ir.Service {
	var out []*ir.Service
	for _, s := range g.api.Services {
		if s.Package == p.ProtoPackage {
			out = append(out, s)
		}
	}
	return out
}

// computeClients fills a package's clients by GAPIC TypeScript's naming
// rules, when GAPIC is not run: <Service>Client in <service_snake>_client.ts,
// the inner calls the RPCs in lowerCamelCase, and the methods the IR pages
// paged.
func (g *gen) computeClients(p *gapicPackage) {
	for _, s := range g.services(p) {
		c := &gapicClient{
			Class: s.ProtoName + "Client",
			File:  "internal/gapic/" + p.Name + "/" + ir.Snake(s.ProtoName) + "_client",
			Calls: map[string]string{}, Paged: map[string]bool{},
		}
		for _, m := range g.serviceRPCs(s) {
			c.Calls[m.RPC] = lowerFirst(m.RPC)
			if m.Pagination != nil {
				c.Paged[m.RPC] = true
			}
		}
		p.Clients[s.ProtoName] = c
	}
}

// serviceRPCs are every method of a service node and its children.
func (g *gen) serviceRPCs(s *ir.Service) []*ir.Method {
	var out []*ir.Method
	var walk func(*ir.Service)
	walk = func(n *ir.Service) {
		out = append(out, n.Methods...)
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(s)
	return out
}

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

// trimServices leaves only the package's selected services in the request
// (GAPIC reads the services of every file it is given, writes a client for every service of a file, and
// refuses one without google.api.default_host), and gives each selected
// service without a default host the client's.
func (g *gen) trimServices(req *pluginpb.CodeGeneratorRequest, p *gapicPackage) {
	selected := map[string]bool{}
	for _, s := range g.services(p) {
		selected[s.Proto] = true
	}
	for _, f := range req.GetProtoFile() {
		var keep []*descriptorpb.ServiceDescriptorProto
		for _, sd := range f.GetService() {
			full := sd.GetName()
			if f.GetPackage() != "" {
				full = f.GetPackage() + "." + full
			}
			if !selected[full] {
				continue
			}
			if sd.Options == nil {
				sd.Options = &descriptorpb.ServiceOptions{}
			}
			if h, _ := proto.GetExtension(sd.Options, annotations.E_DefaultHost).(string); h == "" {
				proto.SetExtension(sd.Options, annotations.E_DefaultHost, g.api.Client.Host)
			}
			keep = append(keep, sd)
		}
		f.Service = keep
	}
}

// gapicHeader is Google's license header on GAPIC's files.
var gapicHeader = regexp.MustCompile(`(?s)\A// Copyright \d+ Google LLC\n(//.*?\n)*?// limitations under the License\.\n`)

// rewrites are the path changes the move into src/internal/gapic/<name>/
// needs.
var rewrites = []struct{ from, to string }{
	{`from '../../protos/protos';`, `from '../protos';`},
	{`require('../../protos/protos.json');`, `require('../protos.json');`},
	{`require('../../../package.json')`, `require('../../../../package.json')`},
}

func (g *gen) rewriteClient(name, src string) (string, error) {
	h := g.licenseHeader("//")
	if loc := gapicHeader.FindStringIndex(src); loc != nil {
		src = h + src[loc[1]:]
	} else {
		return "", fmt.Errorf("sdk: typescript: GAPIC's %s has no Google license header to replace; has GAPIC's output changed?", name)
	}
	for _, r := range rewrites {
		if !strings.Contains(src, r.from) {
			return "", fmt.Errorf("sdk: typescript: GAPIC's %s no longer contains %q; protoc-gen-sdk needs updating for this GAPIC version", name, r.from)
		}
		src = strings.ReplaceAll(src, r.from, r.to)
	}
	return src, nil
}

var (
	classRE    = regexp.MustCompile(`(?m)^export class (\w+) \{`)
	settingsRE = regexp.MustCompile(`constructSettings\(\s*'([\w.]+)'`)
	stubListRE = regexp.MustCompile(`(?s)const \w+StubMethods = \[(.*?)\];`)
	quotedRE   = regexp.MustCompile(`'(\w+)'`)
	pageRE     = regexp.MustCompile(`(\w+): new this\._gaxModule\.PageDescriptor\(`)
)

// readClient reads back what GAPIC wrote for a service: the client class,
// the inner call of every RPC, and the RPCs it pages. It fails if the
// output no longer has the shape the facade relies on.
func readClient(s *ir.Service, src string) (*gapicClient, error) {
	m := classRE.FindStringSubmatch(src)
	if m == nil {
		return nil, fmt.Errorf("sdk: typescript: found no exported client class in GAPIC's client for %s", s.Proto)
	}
	if sm := settingsRE.FindStringSubmatch(src); sm == nil || sm[1] != s.Proto {
		return nil, fmt.Errorf("sdk: typescript: GAPIC's client %s does not construct settings for %s", m[1], s.Proto)
	}
	c := &gapicClient{Class: m[1], Calls: map[string]string{}, Paged: map[string]bool{}}
	sl := stubListRE.FindStringSubmatch(src)
	if sl == nil {
		return nil, fmt.Errorf("sdk: typescript: found no stub method list in GAPIC's client %s", c.Class)
	}
	calls := map[string]string{}
	for _, q := range quotedRE.FindAllStringSubmatch(sl[1], -1) {
		calls[strings.ToLower(q[1])] = q[1]
	}
	paged := map[string]bool{}
	for _, pm := range pageRE.FindAllStringSubmatch(src, -1) {
		paged[pm[1]] = true
	}
	var walk func(*ir.Service) error
	walk = func(n *ir.Service) error {
		for _, meth := range n.Methods {
			call, ok := calls[strings.ToLower(meth.RPC)]
			if !ok {
				return fmt.Errorf("sdk: typescript: GAPIC's client %s has no inner call for %s", c.Class, meth.FullName)
			}
			c.Calls[meth.RPC] = call
			if paged[call] {
				c.Paged[meth.RPC] = true
			}
		}
		for _, ch := range n.Children {
			if err := walk(ch); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(s); err != nil {
		return nil, err
	}
	return c, nil
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
