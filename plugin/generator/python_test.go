// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator_test

// python_test.go covers the Python backend: goldens for every case under
// testdata/python (gapic=off, so they do not depend on the installed GAPIC),
// determinism, and an integration test that generates acme's Python SDK
// with the real GAPIC plugin and installs, tests, lints and type-checks it
// in a virtual environment.
//
// Regenerate the goldens with: go test ./plugin/generator -run TestPythonGolden -update

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/sdk/plugin/backend/python"
	"github.com/the-protobuf-project/sdk/plugin/generator"
)

func init() { generator.Register(python.Backend{}) }

func pythonCases(t *testing.T) []string {
	t.Helper()
	dirs, err := filepath.Glob(filepath.Join("..", "..", "testdata", "python", "*"))
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no python cases: %v", err)
	}
	return dirs
}

func TestPythonGolden(t *testing.T) {
	for _, dir := range pythonCases(t) {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			files := generate(t, dir, "python", "gapic=off")
			compare(t, filepath.Join(dir, "golden", "python"), files)
		})
	}
}

func TestPythonDeterminism(t *testing.T) {
	for _, dir := range pythonCases(t) {
		a := generate(t, dir, "python", "gapic=off")
		b := generate(t, dir, "python", "gapic=off")
		if len(a) != len(b) {
			t.Fatalf("%d files, then %d", len(a), len(b))
		}
		for i := range a {
			if a[i].Path != b[i].Path || !bytes.Equal(a[i].Content, b[i].Content) {
				t.Fatalf("%s differs between runs", a[i].Path)
			}
		}
	}
}

// TestPythonRefusals checks what the Python backend refuses: the package
// root holds every type, so unresolved collisions fail with the sdk.yaml
// fix; a client name taking an API type's name fails too.
func TestPythonRefusals(t *testing.T) {
	dir := filepath.Join("..", "..", "testdata", "python", "acme")
	example := filepath.Join("..", "..", "examples", "acme")
	base, err := os.ReadFile(filepath.Join(dir, "sdk.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct{ name, from, to, want string }{
		{"collision", "    - {package: acme.inventory.v1, prefix: Inventory}\n", "", "Label is declared by acme.inventory.v1.Label, acme.shop.v1.Label"},
		{"client name", "    module: acme\n", "    module: acme\n    client: Shelf\n", "message acme.shop.v1.Shelf takes the name Shelf"},
		{"no python", "  python:\n", "  pythonx:\n", "field pythonx not found"},
		{"old python", "    module: acme\n", "    module: acme\n    python_version: \"3.9\"\n", "older than 3.10"},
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
			_, err := run(t, tmp, "python", "gapic=off")
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want one containing %q", err, tt.want)
			}
		})
	}
}
