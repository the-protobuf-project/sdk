// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

// gapic.go runs protoc-gen-go_gapic, Google's GAPIC generator, as a
// subprocess, once per proto package with a selected service, and keeps its
// output as GAPIC writes it, in internal/gapic/<name>: the SDK's facade is
// built on it, and SDK users never import it.
//
// Why a subprocess with a constructed CodeGeneratorRequest, rather than a
// second plugin entry in the user's buf.gen.yaml:
//
//   - GAPIC must see the API's files with the go_package the pb/ packages
//     got (types.go), one run per proto package (each run writes its own
//     helpers.go and auxiliary.go, which collide within one directory).
//     In buf.gen.yaml that is a managed-mode override per file and a plugin
//     entry per package, kept in sync with sdk.yaml by hand.
//   - The facade is generated knowing exactly which client type GAPIC gave
//     each service and which methods it pages: read back from its output,
//     which only the orchestrating plugin sees.
//   - One buf.gen.yaml entry (protoc-gen-sdk, lang=go) then yields the
//     whole repository.
//
// The only changes to GAPIC's files: its license header (Google's, on code
// generated from someone else's protos) becomes the SDK's, they are gofmt'd,
// and its example tests (snippets dialing Google's endpoints) and
// gapic_metadata.json are left out.

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/pluginpb"
)

// gapicPackage is the GAPIC package of one proto package with a selected
// service.
type gapicPackage struct {
	// ProtoPackage is the proto package; Name the Go package name
	// ("allocation"); Dir its directory ("internal/gapic/allocation");
	// ImportPath the full path.
	ProtoPackage string
	Name         string
	Dir          string
	ImportPath   string
	// Files are the proto files GAPIC generates from: those declaring the
	// package's selected services.
	Files []string
	// Clients maps a proto service's simple name to its GAPIC client type
	// ("ShelfClient"), read from GAPIC's output.
	Clients map[string]string
}

func (g *gen) gapicPackages() []*gapicPackage {
	byProto := map[string]*gapicPackage{}
	var order []string
	for _, s := range g.api.Services {
		p := byProto[s.Package]
		if p == nil {
			name := g.types.pbPkg[s.Package]
			p = &gapicPackage{ProtoPackage: s.Package, Name: name, Dir: "internal/gapic/" + name, Clients: map[string]string{}}
			p.ImportPath = g.module + "/" + p.Dir
			byProto[s.Package] = p
			order = append(order, s.Package)
		}
		if !contains(p.Files, s.File) {
			p.Files = append(p.Files, s.File)
		}
	}
	out := make([]*gapicPackage, 0, len(order))
	for _, pp := range order {
		sort.Strings(byProto[pp].Files)
		out = append(out, byProto[pp])
	}
	return out
}

// runGAPIC generates one package's GAPIC clients.
func (g *gen) runGAPIC(p *gapicPackage) ([]genFile, error) {
	req := proto.Clone(g.types.gapicReq).(*pluginpb.CodeGeneratorRequest)
	req.FileToGenerate = append([]string(nil), p.Files...)
	params := []string{
		"go-gapic-package=" + p.ImportPath + ";" + p.Name,
		"module=" + g.module,
		"transport=grpc",
		"omit-snippets",
	}
	if sc := g.goCfg.GAPIC.ServiceConfig; sc != "" {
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
		return nil, fmt.Errorf("sdk: go: GAPIC (%s) on %s: %v\n%s", g.gapicPlugin, p.ProtoPackage, err, stderr.String())
	}
	resp := &pluginpb.CodeGeneratorResponse{}
	if err := proto.Unmarshal(stdout.Bytes(), resp); err != nil {
		return nil, fmt.Errorf("sdk: go: GAPIC response: %w", err)
	}
	if resp.Error != nil {
		return nil, fmt.Errorf("sdk: go: GAPIC on %s: %s", p.ProtoPackage, resp.GetError())
	}
	// A file without a name continues the previous one (protoc's plugin
	// protocol); GAPIC writes large files in such chunks.
	var merged []*pluginpb.CodeGeneratorResponse_File
	for _, f := range resp.File {
		if f.GetName() == "" && len(merged) > 0 {
			last := merged[len(merged)-1]
			last.Content = proto.String(last.GetContent() + f.GetContent())
			continue
		}
		if f.GetInsertionPoint() != "" {
			return nil, fmt.Errorf("sdk: go: GAPIC wrote to insertion point %s of %s, which protoc-gen-sdk does not support", f.GetInsertionPoint(), f.GetName())
		}
		merged = append(merged, &pluginpb.CodeGeneratorResponse_File{Name: proto.String(f.GetName()), Content: proto.String(f.GetContent())})
	}
	if dump := os.Getenv("PROTOC_GEN_SDK_DUMP_GAPIC"); dump != "" {
		for _, f := range merged {
			dst := filepath.Join(dump, f.GetName())
			_ = os.MkdirAll(filepath.Dir(dst), 0o755)
			_ = os.WriteFile(dst, []byte(f.GetContent()), 0o644)
		}
	}
	var out []genFile
	for _, f := range merged {
		name := f.GetName()
		switch {
		case !strings.HasSuffix(name, ".go"):
			continue // gapic_metadata.json
		case strings.HasSuffix(name, "_test.go"):
			continue // example snippets dialing Google's endpoints
		case !strings.HasPrefix(name, p.Dir+"/"):
			return nil, fmt.Errorf("sdk: go: GAPIC wrote %s outside %s", name, p.Dir)
		}
		src := []byte(f.GetContent())
		if h := g.licenseHeader("//"); h != "" {
			src = gapicHeader.ReplaceAll(src, []byte(h+"\n"))
		}
		// gofmt only (GAPIC predates gofmt's doc-comment rules), so the
		// repository's own gofmt check holds.
		if formatted, err := format.Source(src); err == nil {
			src = formatted
		}
		out = append(out, genFile{path: name, content: src})
	}
	if err := g.readClients(p, out); err != nil {
		return nil, err
	}
	return out, nil
}

// gapicHeader is GAPIC's license header.
var gapicHeader = regexp.MustCompile(`(?s)\A// Copyright \d+ Google LLC\n(//.*?\n)*\n`)

// stubServices are the simple names of every service in a package's GAPIC
// files: GAPIC generates (and needs stubs for) all of them.
func (g *gen) stubServices(p *gapicPackage) []string {
	var out []string
	for _, path := range p.Files {
		if pf := g.types.plugin.FilesByPath[path]; pf != nil {
			for _, s := range pf.Services {
				out = append(out, s.GoName)
			}
		}
	}
	return out
}

var newClientRE = regexp.MustCompile(`^New(\w*)Client$`)

// readClients finds, in GAPIC's output, the client type each service got:
// the New<X>Client(ctx, opts...) whose body calls the service's stub
// constructor, pb.New<Service>Client.
func (g *gen) readClients(p *gapicPackage, files []genFile) error {
	stubs := map[string]string{}
	for _, s := range g.stubServices(p) {
		stubs["New"+s+"Client"] = s
	}
	for _, gf := range files {
		f, err := parser.ParseFile(token.NewFileSet(), gf.path, gf.content, 0)
		if err != nil {
			return fmt.Errorf("sdk: go: GAPIC's %s: %w", gf.path, err)
		}
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Recv != nil || fd.Body == nil {
				continue
			}
			m := newClientRE.FindStringSubmatch(fd.Name.Name)
			if m == nil {
				continue
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
						if s, ok := stubs[sel.Sel.Name]; ok {
							p.Clients[s] = m[1] + "Client"
						}
					}
				}
				return true
			})
		}
	}
	for _, s := range g.api.Services {
		if s.Package != p.ProtoPackage {
			continue
		}
		if _, ok := p.Clients[s.ProtoName]; !ok {
			return fmt.Errorf("sdk: go: found no GAPIC client for %s in GAPIC's output for %s", s.Proto, p.ProtoPackage)
		}
	}
	return nil
}
