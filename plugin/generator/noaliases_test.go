// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

// TestNoAliases holds the generated Go to the owner's rule: no import is
// renamed. protoc-gen-go spells every import with its package's own name
// (protoreflect "…/protoreflect"); that is not a rename, so only a name
// differing from the path's package name fails. Type aliases are allowed,
// and only where the root package re-declares the service package's names
// (aliases.go), each an alias of the same name there.
func TestNoAliases(t *testing.T) {
	for _, dir := range cases(t) {
		for _, f := range generate(t, dir, "go", "gapic=off") {
			if !strings.HasSuffix(f.Path, ".go") || strings.HasPrefix(f.Path, "api/") {
				continue
			}
			af, err := parser.ParseFile(token.NewFileSet(), f.Path, f.Content, 0)
			if err != nil {
				t.Fatalf("%s: %v", f.Path, err)
			}
			for _, imp := range af.Imports {
				p := strings.Trim(imp.Path.Value, `"`)
				base := p[strings.LastIndex(p, "/")+1:]
				if imp.Name != nil && imp.Name.Name != "_" && imp.Name.Name != base {
					t.Errorf("%s renames import %s as %s", f.Path, imp.Path.Value, imp.Name.Name)
				}
			}
			ast.Inspect(af, func(n ast.Node) bool {
				ts, ok := n.(*ast.TypeSpec)
				if !ok || !ts.Assign.IsValid() {
					return true
				}
				target := ts.Type
				if ix, ok := target.(*ast.IndexExpr); ok {
					target = ix.X
				}
				if ix, ok := target.(*ast.IndexListExpr); ok {
					target = ix.X
				}
				sel, ok := target.(*ast.SelectorExpr)
				if f.Path != "aliases.go" || !ok || sel.Sel.Name != ts.Name.Name {
					t.Errorf("%s declares type alias %s outside the root's aliases of package service", f.Path, ts.Name.Name)
				}
				return true
			})
		}
	}
}
