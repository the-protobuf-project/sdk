// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator_test

// golden_test.go generates every case under testdata/cases twice — the IR
// (lang=ir) and the Go repository (lang=go with gapic=off, so the goldens do
// not depend on the installed GAPIC version; integration_test.go runs GAPIC)
// — and compares the output byte for byte with the committed golden trees.
//
// Regenerate with: go test ./plugin/generator -run TestGolden -update

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/the-protobuf-project/sdk/internal/testproto"
	"github.com/the-protobuf-project/sdk/plugin/backend"
	"github.com/the-protobuf-project/sdk/plugin/backend/golang"
	"github.com/the-protobuf-project/sdk/plugin/backend/rust"
	"github.com/the-protobuf-project/sdk/plugin/config"
	"github.com/the-protobuf-project/sdk/plugin/generator"
)

var update = flag.Bool("update", false, "rewrite the golden files")

func TestMain(m *testing.M) {
	// The Rust backend runs this binary as librarian's protoc.
	if rust.IsProtoc(os.Args[0]) {
		if err := rust.RunProtoc(os.Args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	generator.Register(golang.Backend{})
	os.Exit(m.Run())
}

// generate runs one case for lang with extra parameters.
func generate(t *testing.T, dir, lang string, extra ...string) []backend.File {
	t.Helper()
	files, err := run(dir, lang, extra...)
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// run generates a case directory: its "source" file names the example
// (relative to the repository root) whose proto/ and sdk.yaml it uses;
// without one, the case holds them itself. imports/ stands in for the
// example's BSR dependencies (service.v1).
func run(dir, lang string, extra ...string) ([]backend.File, error) {
	src := dir
	if b, err := os.ReadFile(filepath.Join(dir, "source")); err == nil {
		src = filepath.Join("..", "..", strings.TrimSpace(string(b)))
	}
	protoDir := filepath.Join(src, "proto")
	// Every file of the module is generated, as buf generate passes them.
	var module []string
	_ = filepath.WalkDir(protoDir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".proto") {
			rel, _ := filepath.Rel(protoDir, p)
			module = append(module, filepath.ToSlash(rel))
		}
		return nil
	})
	cfg := filepath.Join(src, "sdk.yaml")
	if _, err := os.Stat(filepath.Join(dir, "sdk.yaml")); err == nil {
		cfg = filepath.Join(dir, "sdk.yaml") // the case's own configuration of the example
	}
	param := strings.Join(append([]string{"lang=" + lang, "config=" + cfg}, extra...), ",")
	req, err := testproto.Request(protoDir, []string{filepath.Join(dir, "imports")}, module, param)
	if err != nil {
		return nil, err
	}
	return generator.Generate(req, "test")
}

func cases(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join("..", "..", "testdata", "cases"))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			out = append(out, filepath.Join("..", "..", "testdata", "cases", e.Name()))
		}
	}
	if len(out) == 0 {
		t.Fatal("no cases")
	}
	return out
}

func TestGolden(t *testing.T) {
	for _, dir := range cases(t) {
		for _, lang := range []string{"ir", "go"} {
			t.Run(filepath.Base(dir)+"/"+lang, func(t *testing.T) {
				files := generate(t, dir, lang, "gapic=off")
				compare(t, filepath.Join(dir, "golden", lang), files)
			})
		}
	}
}

// TestDeterminism generates each case twice and requires identical output.
func TestDeterminism(t *testing.T) {
	for _, dir := range cases(t) {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			a := generate(t, dir, "go", "gapic=off")
			b := generate(t, dir, "go", "gapic=off")
			if len(a) != len(b) {
				t.Fatalf("%d files, then %d", len(a), len(b))
			}
			for i := range a {
				if a[i].Path != b[i].Path || !bytes.Equal(a[i].Content, b[i].Content) {
					t.Fatalf("%s differs between runs", a[i].Path)
				}
			}
		})
	}
}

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

// TestRefusals checks inputs the generator must refuse, with a message
// that says how to fix them.
func TestRefusals(t *testing.T) {
	dir := filepath.Join("..", "..", "testdata", "cases", "acme")
	example := filepath.Join("..", "..", "examples", "acme")
	base, err := os.ReadFile(filepath.Join(example, "sdk.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, from, to, want string
		lang                 string
	}{
		// Only a backend that flattens every package's types into one
		// namespace (lang=ir stands in for TypeScript's) refuses collisions.
		{"collision", "    - {package: acme.inventory.v1, prefix: Inventory}\n", "", "Label is declared by acme.inventory.v1.Label, acme.shop.v1.Label", "ir"},
		{"unknown service", "  - proto: acme.inventory.v1.Inventory\n", "  - proto: acme.inventory.v1.Nope\n", "acme.inventory.v1.Nope is not in the input", ""},
		{"duplicate field", "    name: Stock\n", "    name: Shelves\n", "both take the client field Shelves", ""},
		{"reserved name", "  - proto: acme.inventory.v1.Inventory\n    name: Stock\n", "  - proto: acme.inventory.v1.Inventory\n    name: Stock\n    type: Client\n", "takes the type name Client", ""},
		{"bad auth", "    type: api_key\n", "    type: oauth\n", "client.auth.type", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			y := strings.Replace(string(base), tt.from, tt.to, 1)
			if y == string(base) {
				t.Fatalf("the edit %q does not apply", tt.from)
			}
			tmp := t.TempDir()
			if err := os.WriteFile(filepath.Join(tmp, "sdk.yaml"), []byte(y), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.CopyFS(filepath.Join(tmp, "proto"), os.DirFS(filepath.Join(example, "proto"))); err != nil {
				t.Fatal(err)
			}
			if err := os.CopyFS(filepath.Join(tmp, "imports"), os.DirFS(filepath.Join(dir, "imports"))); err != nil {
				t.Fatal(err)
			}
			lang := tt.lang
			if lang == "" {
				lang = "go"
			}
			_, err := run(tmp, lang, "gapic=off")
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want one containing %q", err, tt.want)
			}
		})
	}
}

func TestConfigUnknownKey(t *testing.T) {
	_, err := config.Parse([]byte("version: 1\nname: x\nservise: []\n"))
	if err == nil || !strings.Contains(err.Error(), "servise") {
		t.Fatalf("err = %v, want the unknown key named", err)
	}
}

func compare(t *testing.T, goldenDir string, files []backend.File) {
	t.Helper()
	if *update {
		if err := os.RemoveAll(goldenDir); err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			p := filepath.Join(goldenDir, filepath.FromSlash(f.Path))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, f.Content, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return
	}
	want := map[string][]byte{}
	err := filepath.WalkDir(goldenDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		rel, _ := filepath.Rel(goldenDir, p)
		want[filepath.ToSlash(rel)] = b
		return err
	})
	if err != nil {
		t.Fatalf("read goldens (run with -update): %v", err)
	}
	got := map[string]bool{}
	for _, f := range files {
		got[f.Path] = true
		w, ok := want[f.Path]
		if !ok {
			t.Errorf("%s: generated but has no golden", f.Path)
			continue
		}
		if !bytes.Equal(w, f.Content) {
			t.Errorf("%s differs from its golden at line %d", f.Path, firstDiff(w, f.Content))
		}
	}
	var missing []string
	for p := range want {
		if !got[p] {
			missing = append(missing, p)
		}
	}
	sort.Strings(missing)
	for _, p := range missing {
		t.Errorf("%s: golden but not generated", p)
	}
}

func firstDiff(a, b []byte) int {
	al, bl := strings.Split(string(a), "\n"), strings.Split(string(b), "\n")
	for i := 0; i < len(al) && i < len(bl); i++ {
		if al[i] != bl[i] {
			return i + 1
		}
	}
	return min(len(al), len(bl)) + 1
}
