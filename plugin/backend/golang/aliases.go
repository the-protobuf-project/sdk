// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/printer"
	"go/token"
	"path"
	"strings"
)

// aliases is the root package's aliases.go: every exported name of the
// service package (files, the rendered service package sources, by path),
// declared at the root as an alias of it, with its doc comment. Types are
// type aliases, generic ones with their type parameters; constants and
// variables are declared as the service package's; functions are variables
// holding them. The SDK's users then need only the root package.
func (g *gen) aliases(files []genFile, impl string) (genFile, error) {
	fset := token.NewFileSet()
	var types, consts, vars, funcs bytes.Buffer
	for _, f := range files {
		if path.Dir(f.path) != "service" || strings.HasSuffix(f.path, "_test.go") {
			continue
		}
		af, err := parser.ParseFile(fset, f.path, f.content, parser.ParseComments)
		if err != nil {
			return genFile{}, fmt.Errorf("sdk: go: aliases: %w", err)
		}
		for _, d := range af.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if d.Recv != nil || !d.Name.IsExported() || d.Type.TypeParams != nil {
					continue
				}
				writeDoc(&funcs, d.Doc)
				fmt.Fprintf(&funcs, "var %s = service.%s\n\n", d.Name.Name, d.Name.Name)
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					doc := d.Doc
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if !s.Name.IsExported() {
							continue
						}
						if s.Doc != nil {
							doc = s.Doc
						}
						writeDoc(&types, doc)
						params, args := "", ""
						if s.TypeParams != nil {
							var decls, names []string
							for _, fl := range s.TypeParams.List {
								var c bytes.Buffer
								if err := printer.Fprint(&c, fset, fl.Type); err != nil {
									return genFile{}, err
								}
								var ns []string
								for _, n := range fl.Names {
									ns = append(ns, n.Name)
								}
								names = append(names, ns...)
								decls = append(decls, strings.Join(ns, ", ")+" "+c.String())
							}
							params = "[" + strings.Join(decls, ", ") + "]"
							args = "[" + strings.Join(names, ", ") + "]"
						}
						fmt.Fprintf(&types, "type %s%s = service.%s%s\n\n", s.Name.Name, params, s.Name.Name, args)
					case *ast.ValueSpec:
						if s.Doc != nil || len(d.Specs) > 1 {
							doc = s.Doc
						}
						out := &vars
						if d.Tok == token.CONST {
							out = &consts
						}
						for _, n := range s.Names {
							if !n.IsExported() {
								continue
							}
							writeDoc(out, doc)
							fmt.Fprintf(out, "%s %s = service.%s\n\n", d.Tok, n.Name, n.Name)
						}
					}
				}
			}
		}
	}
	var b bytes.Buffer
	b.WriteString(g.banner() + "\n")
	fmt.Fprintf(&b, "package %s\n\nimport %q\n\n", g.pkg, impl)
	b.WriteString("// The service package's names, for use from this package.\n\n")
	for _, part := range []*bytes.Buffer{&types, &consts, &vars, &funcs} {
		b.Write(part.Bytes())
	}
	src, err := format.Source(b.Bytes())
	if err != nil {
		return genFile{}, fmt.Errorf("sdk: go: aliases: %w", err)
	}
	return genFile{path: "aliases.go", content: src}, nil
}

// writeDoc writes a doc comment, as written.
func writeDoc(b *bytes.Buffer, doc *ast.CommentGroup) {
	if doc == nil {
		return
	}
	for _, c := range doc.List {
		b.WriteString(c.Text + "\n")
	}
}
