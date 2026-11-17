// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator_test

// rust_test.go covers the Rust backend: goldens for every case under
// testdata/rust (gapic=off, so they do not depend on the installed
// librarian; rustfmt formats them, so they need it), determinism, and an
// integration test that generates acme's Rust SDK with librarian and runs
// cargo fmt --check, cargo test (every method against a fake gRPC server),
// clippy and rustdoc on it.
//
// Regenerate the goldens with: go test ./plugin/generator -run TestRustGolden -update

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/sdk/plugin/backend/rust"
	"github.com/the-protobuf-project/sdk/plugin/generator"
)

func init() { generator.Register(rust.Backend{}) }

func rustCases(t *testing.T) []string {
	t.Helper()
	if _, err := exec.LookPath("rustfmt"); err != nil {
		t.Skip("rustfmt not on PATH: the Rust goldens are formatted with it")
	}
	dirs, err := filepath.Glob(filepath.Join("..", "..", "testdata", "rust", "*"))
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no rust cases: %v", err)
	}
	return dirs
}

func TestRustGolden(t *testing.T) {
	for _, dir := range rustCases(t) {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			files := generate(t, dir, "rust", "gapic=off")
			compare(t, filepath.Join(dir, "golden", "rust"), files)
		})
	}
}

func TestRustDeterminism(t *testing.T) {
	for _, dir := range rustCases(t) {
		a := generate(t, dir, "rust", "gapic=off")
		b := generate(t, dir, "rust", "gapic=off")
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

// TestRustDependencyOverride checks that languages.rust.dependencies moves
// a workspace dependency's version and keeps its features.
func TestRustDependencyOverride(t *testing.T) {
	rustCases(t)
	dir := t.TempDir()
	src := filepath.Join("..", "..", "testdata", "rust", "acme")
	b, err := os.ReadFile(filepath.Join(src, "sdk.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := strings.Replace(string(b), "    crate: acme-shop\n", "    crate: acme-shop\n    dependencies: {base64: \"0.99\"}\n", 1)
	if err := os.WriteFile(filepath.Join(dir, "sdk.yaml"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	// source names the example relative to the repository root.
	source, err := os.ReadFile(filepath.Join(src, "source"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "source"), source, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(filepath.Join(dir, "imports"), os.DirFS(filepath.Join(src, "imports"))); err != nil {
		t.Fatal(err)
	}
	files := generate(t, dir, "rust", "gapic=off")
	for _, f := range files {
		if f.Path == "Cargo.toml" {
			want := `base64 = { default-features = false, version = "0.99", features = ["std"] }`
			if !strings.Contains(string(f.Content), want) {
				t.Fatalf("Cargo.toml lacks %s", want)
			}
			return
		}
	}
	t.Fatal("no Cargo.toml")
}

// TestIntegrationRustSDK generates acme's Rust SDK with librarian, then
// runs cargo fmt --check, cargo test, clippy and rustdoc on it. It needs
// librarian, cargo, rustfmt and taplo on PATH and the crates.io index; it
// is skipped with -short or without them.
func TestIntegrationRustSDK(t *testing.T) {
	if testing.Short() {
		t.Skip("-short")
	}
	for _, tool := range []string{"librarian", "cargo", "rustfmt", "taplo"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not on PATH (brew install the-protobuf-project/tap/librarian taplo; rustup)", tool)
		}
	}
	files := generate(t, filepath.Join("..", "..", "testdata", "rust", "acme"), "rust")
	out := t.TempDir()
	var gapic int
	for _, f := range files {
		p := filepath.Join(out, filepath.FromSlash(f.Path))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, f.Content, 0o644); err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(f.Path, "gapic/") {
			gapic++
		}
	}
	if gapic == 0 {
		t.Fatal("librarian wrote nothing under gapic/")
	}
	steps := [][]string{
		{"cargo", "fmt", "--all", "--check"},
		{"cargo", "test", "--workspace", "--quiet"},
		{"cargo", "clippy", "-p", "acme-shop", "--all-targets", "--quiet", "--", "-D", "warnings"},
		{"cargo", "doc", "-p", "acme-shop", "--no-deps", "--quiet"},
	}
	for _, args := range steps {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = out
		cmd.Env = append(os.Environ(), "RUSTDOCFLAGS=-D warnings", "CARGO_TARGET_DIR="+rustTarget(t))
		b, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", strings.Join(args, " "), err, b)
		}
		if args[1] == "test" {
			t.Logf("cargo test:\n%s", b)
		}
	}
}

// rustTarget is a target directory kept between runs ($SDK_CARGO_TARGET,
// else under the user cache), so the dependencies build once.
func rustTarget(t *testing.T) string {
	if d := os.Getenv("SDK_CARGO_TARGET"); d != "" {
		return d
	}
	d, err := os.UserCacheDir()
	if err != nil {
		return filepath.Join(t.TempDir(), "target")
	}
	return filepath.Join(d, "protoc-gen-sdk", "rust-target")
}
