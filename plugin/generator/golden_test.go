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
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/sdk/internal/testproto"
	"github.com/the-protobuf-project/sdk/plugin/backend"
	"github.com/the-protobuf-project/sdk/plugin/backend/golang"
	"github.com/the-protobuf-project/sdk/plugin/backend/rust"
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
