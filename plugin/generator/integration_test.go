// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator_test

// integration_test.go generates the acme and acme-streaming cases with the
// real GAPIC plugin into a temporary directory and builds, vets and tests
// the result. The
// generated SDK's own tests run its client — facade, GAPIC clients, gRPC
// stubs — against an in-process fake gRPC server: every method, errors and
// sentinels, metadata, per-service and per-call options, timeouts, retries
// and pagination.
//
// It needs protoc-gen-go_gapic on PATH and the Go module cache or network
// (go mod tidy); it is skipped with -short or without the plugin.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestIntegrationGeneratedSDK(t *testing.T) {
	if testing.Short() {
		t.Skip("-short")
	}
	if _, err := exec.LookPath("protoc-gen-go_gapic"); err != nil {
		t.Skip("protoc-gen-go_gapic not on PATH (brew install the-protobuf-project/tap/protoc-gen-go-gapic)")
	}
	for _, c := range []string{"acme", "acme-streaming"} {
		t.Run(c, func(t *testing.T) {
			integrationGo(t, filepath.Join("..", "..", "testdata", "cases", c))
		})
	}
}

// integrationGo generates a case with GAPIC and runs go mod tidy, build,
// vet and test on it.
func integrationGo(t *testing.T, dir string) {
	t.Helper()
	files := generate(t, dir, "go")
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
		if strings.HasPrefix(f.Path, "internal/gapic/") {
			gapic++
		}
	}
	if gapic == 0 {
		t.Fatal("GAPIC wrote nothing under internal/gapic")
	}
	for _, args := range [][]string{
		{"mod", "tidy"},
		{"build", "./..."},
		{"vet", "./..."},
		{"test", "-count=1", "./..."},
	} {
		cmd := exec.Command("go", args...)
		cmd.Dir = out
		cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod")
		b, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("go %s: %v\n%s", strings.Join(args, " "), err, b)
		}
		if args[0] == "test" {
			t.Logf("go test:\n%s", b)
		}
	}
}

// TestIntegrationGRPCOutput builds the grpc output (messages and gRPC
// client stubs only; no GAPIC needed).
func TestIntegrationGRPCOutput(t *testing.T) {
	if testing.Short() {
		t.Skip("-short")
	}
	files := generate(t, filepath.Join("..", "..", "testdata", "cases", "acme-grpc"), "go")
	out := t.TempDir()
	for _, f := range files {
		p := filepath.Join(out, filepath.FromSlash(f.Path))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, f.Content, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"mod", "tidy"}, {"build", "./..."}, {"vet", "./..."}} {
		cmd := exec.Command("go", args...)
		cmd.Dir = out
		cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod")
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("go %s: %v\n%s", strings.Join(args, " "), err, b)
		}
	}
}
