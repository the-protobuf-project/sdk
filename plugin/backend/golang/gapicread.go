// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
)

// gapicHeader is GAPIC's license header.
var gapicHeader = regexp.MustCompile(`(?s)\A// Copyright \d+ Google LLC\n(//.*?\n)*\n`)

// stubServices are the simple names of every service in a package's GAPIC
// files: GAPIC generates (and needs stubs for) all of them.
func (g *gen) stubServices(p *gapicPackage) []string {
	var out []string
	for _, path := range p.Files {
		fd, err := g.types.files.FindFileByPath(path)
		if err != nil {
			continue
		}
		svcs := fd.Services()
		for i := 0; i < svcs.Len(); i++ {
			out = append(out, g.types.names.Service(svcs.Get(i)))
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
