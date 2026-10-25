// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

// imports.go knows the package names imports declare, and formats the
// import blocks of the files protoc-gen-sdk writes itself: never renamed,
// the standard library first.

import (
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// declaredNames are the package names of imports whose name is not their
// path's last element.
var declaredNames = map[string]string{
	"github.com/googleapis/gax-go/v2":      "gax",
	"google.golang.org/api/transport/grpc": "grpc",
	"google.golang.org/api/transport/http": "http",
	"gopkg.in/yaml.v3":                     "yaml",
}

var majorVersion = regexp.MustCompile(`^v[0-9]+$`)

// declaredName is the package name an import path declares, as far as the
// generator knows: from the protogen files, the table above, or the path.
func declaredName(importPath string, pkgName map[string]string) string {
	if n, ok := pkgName[importPath]; ok {
		return n
	}
	if n, ok := declaredNames[importPath]; ok {
		return n
	}
	base := path.Base(importPath)
	if majorVersion.MatchString(base) {
		base = path.Base(path.Dir(importPath))
	}
	return strings.NewReplacer("-", "_", ".", "_").Replace(base)
}

// sortImports rewrites src's import declarations as one grouped block.
func sortImports(src []byte) ([]byte, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, parser.ParseComments|parser.ImportsOnly)
	if err != nil {
		return nil, err
	}
	var std, other []string
	used := map[string]bool{}
	start, end := -1, -1
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok || g.Tok != token.IMPORT {
			continue
		}
		if start < 0 {
			start = fset.Position(g.Pos()).Offset
		}
		end = fset.Position(g.End()).Offset
		for _, s := range g.Specs {
			spec := s.(*ast.ImportSpec)
			p, _ := strconv.Unquote(spec.Path.Value)
			line := strconv.Quote(p)
			if spec.Name != nil {
				line = spec.Name.Name + " " + line
			}
			if used[line] {
				continue
			}
			used[line] = true
			if strings.Contains(strings.SplitN(p, "/", 2)[0], ".") {
				other = append(other, line)
			} else {
				std = append(std, line)
			}
		}
	}
	if start < 0 {
		return format.Source(src)
	}
	sort.Strings(std)
	sort.Strings(other)
	var b strings.Builder
	b.WriteString("import (\n")
	for _, l := range std {
		b.WriteString("\t" + l + "\n")
	}
	if len(std) > 0 && len(other) > 0 {
		b.WriteString("\n")
	}
	for _, l := range other {
		b.WriteString("\t" + l + "\n")
	}
	b.WriteString(")")
	out := append([]byte{}, src[:start]...)
	out = append(out, b.String()...)
	out = append(out, src[end:]...)
	return format.Source(out)
}
