// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator_test

// typescript_test.go covers the TypeScript backend: goldens of the acme
// repository it generates (gapic=off, so they do not depend on the installed
// GAPIC; the cases live in testdata/typescript, each with its own sdk.yaml,
// so the Go goldens are untouched), determinism, and an integration test
// that generates acme with the real GAPIC TypeScript plugin and runs the
// package's own install, typecheck, lint, tests (fake gRPC and REST servers,
// the browser bundle) and build.
//
// Regenerate the goldens with: go test ./plugin/generator -run TestGoldenTypeScript -update

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/sdk/plugin/backend/typescript"
	"github.com/the-protobuf-project/sdk/plugin/generator"
)

func init() { generator.Register(typescript.Backend{}) }

func tsCases(t *testing.T) []string {
	t.Helper()
	root := filepath.Join("..", "..", "testdata", "typescript")
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			out = append(out, filepath.Join(root, e.Name()))
		}
	}
	if len(out) == 0 {
		t.Fatal("no TypeScript cases")
	}
	return out
}

func TestGoldenTypeScript(t *testing.T) {
	for _, dir := range tsCases(t) {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			files := generate(t, dir, "typescript", "gapic=off")
			compare(t, filepath.Join(dir, "golden", "typescript"), files)
		})
	}
}

func TestDeterminismTypeScript(t *testing.T) {
	for _, dir := range tsCases(t) {
		a := generate(t, dir, "typescript", "gapic=off")
		b := generate(t, dir, "typescript", "gapic=off")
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

// tsGAPIC is the GAPIC TypeScript plugin the integration test runs:
// $PROTOC_GEN_TYPESCRIPT_GAPIC, else protoc-gen-typescript_gapic on PATH.
func tsGAPIC() string {
	if p := os.Getenv("PROTOC_GEN_TYPESCRIPT_GAPIC"); p != "" {
		return p
	}
	if p, err := exec.LookPath("protoc-gen-typescript_gapic"); err == nil {
		return p
	}
	return ""
}

func TestIntegrationTypeScriptSDK(t *testing.T) {
	if testing.Short() {
		t.Skip("-short")
	}
	for _, tool := range []string{"node", "npm"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not on PATH: the TypeScript integration test needs Node.js", tool)
		}
	}
	gapic := tsGAPIC()
	if gapic == "" {
		t.Skip("protoc-gen-typescript_gapic not found (brew install the-protobuf-project/tap/protoc-gen-typescript-gapic, or set PROTOC_GEN_TYPESCRIPT_GAPIC)")
	}
	dir := filepath.Join("..", "..", "testdata", "typescript", "acme")
	files, err := run(t, dir, "typescript", "gapic="+gapic)
	if err != nil {
		if strings.Contains(err.Error(), "ERR_MODULE_NOT_FOUND") {
			t.Skipf("the GAPIC TypeScript plugin at %s is incomplete (a module is missing); set PROTOC_GEN_TYPESCRIPT_GAPIC to a working one:\n%v", gapic, err)
		}
		t.Fatal(err)
	}
	out := t.TempDir()
	var gapicFiles int
	for _, f := range files {
		p := filepath.Join(out, filepath.FromSlash(f.Path))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, f.Content, 0o644); err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(f.Path, "src/internal/gapic/") && strings.HasSuffix(f.Path, "_client.ts") {
			gapicFiles++
		}
	}
	if gapicFiles == 0 {
		t.Fatal("GAPIC wrote no client under src/internal/gapic")
	}
	for _, args := range [][]string{
		{"install", "--no-audit", "--no-fund"}, // writes package-lock.json, which npm ci needs
		{"ci", "--no-audit", "--no-fund"},
		{"run", "typecheck"},
		{"run", "lint"},
		{"test"},
		{"run", "build"},
	} {
		cmd := exec.Command("npm", args...)
		cmd.Dir = out
		b, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("npm %s: %v\n%s", strings.Join(args, " "), err, b)
		}
		if args[0] == "test" {
			t.Logf("npm test:\n%s", b)
		}
	}
	for _, f := range []string{"dist/index.js", "dist/index.mjs", "dist/browser.mjs", "dist/types/index.d.ts"} {
		if _, err := os.Stat(filepath.Join(out, f)); err != nil {
			t.Errorf("npm run build wrote no %s", f)
		}
	}
}
