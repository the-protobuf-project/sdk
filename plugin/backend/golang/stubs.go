// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

// stubs.go writes the gRPC client stubs GAPIC's clients call into each
// internal/gapic package. GAPIC
// expects them next to the messages, as Google lays packages out; here the
// messages are the root package's and the stubs stay internal, so the SDK's
// public surface is the facade and the types only.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"strings"
)

type stubFile struct {
	Pkg      string // the pb package's name
	Services []*stubService
}

type stubService struct {
	Name     string // ShelfService
	FullName string // acme.shop.v1.ShelfService
	Lower    string // holdService
	Methods  []*stubMethod
}

type stubMethod struct {
	Name   string
	Path   string
	Input  string // proto full name
	Output string
	// ClientStreams and ServerStreams give the streaming shape; the stream
	// type is <Service>_<Method>Client, as protoc-gen-go-grpc names it.
	ClientStreams bool
	ServerStreams bool
}

// stubs writes the gRPC client stubs of a package's service files into its
// pb package, beside the messages, where GAPIC expects them:
// pb/shoppb/hold_service_grpc.pb.go.
func (g *gen) stubs(p *gapicPackage) ([]genFile, error) {
	var out []genFile
	for _, path := range p.Files {
		pf, err := g.types.files.FindFileByPath(path)
		gf, ok := g.types.names.File(path)
		if err != nil || !ok || pf.Services().Len() == 0 {
			continue
		}
		sf := &stubFile{Pkg: gf.PackageName}
		for i := 0; i < pf.Services().Len(); i++ {
			s := pf.Services().Get(i)
			name := g.types.names.Service(s)
			ss := &stubService{Name: name, FullName: string(s.FullName()), Lower: lowerFirst(name)}
			// Every method, streaming and excluded ones too: GAPIC's client
			// calls each method of the service, whatever the facade keeps.
			for j := 0; j < s.Methods().Len(); j++ {
				m := s.Methods().Get(j)
				ss.Methods = append(ss.Methods, &stubMethod{
					Name: g.types.names.Method(m), Path: "/" + string(s.FullName()) + "/" + string(m.Name()),
					Input: string(m.Input().FullName()), Output: string(m.Output().FullName()),
					ClientStreams: m.IsStreamingClient(), ServerStreams: m.IsStreamingServer(),
				})
			}
			sf.Services = append(sf.Services, ss)
		}
		src, err := g.renderGo("types/grpc.pb.go.tmpl", gf.ImportPath, sf)
		if err != nil {
			return nil, err
		}
		base := strings.TrimSuffix(path[strings.LastIndex(path, "/")+1:], ".proto")
		out = append(out, genFile{path: "pb/" + gf.PackageName + "/" + base + "_grpc.pb.go", content: src})
	}
	return out, nil
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

var iteratorResult = regexp.MustCompile(`Iterator$`)

// readPaging records which GAPIC client methods return an iterator.
func (g *gen) readPaging(p *gapicPackage, files []genFile) {
	for _, gf := range files {
		f, err := parser.ParseFile(token.NewFileSet(), gf.path, gf.content, 0)
		if err != nil {
			continue
		}
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Recv == nil || len(fd.Recv.List) != 1 || fd.Type.Results == nil || len(fd.Type.Results.List) != 1 {
				continue
			}
			star, ok := fd.Recv.List[0].Type.(*ast.StarExpr)
			if !ok {
				continue
			}
			recv, ok := star.X.(*ast.Ident)
			if !ok || !strings.HasSuffix(recv.Name, "Client") || strings.ToLower(recv.Name[:1]) == recv.Name[:1] {
				continue
			}
			if res, ok := fd.Type.Results.List[0].Type.(*ast.StarExpr); ok {
				if id, ok := res.X.(*ast.Ident); ok && iteratorResult.MatchString(id.Name) {
					g.paged[p.Name+"."+recv.Name+"."+fd.Name.Name] = true
				}
			}
		}
	}
}
