// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator_test

// endpoint_test.go covers client.endpoint as a Unix socket: the Go and
// Python SDKs dial it as written (gRPC takes unix:path and unix:///path);
// the TypeScript and Rust backends refuse it.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// unixCase writes the acme example with client.endpoint set to endpoint
// and every language configured, and returns its directory.
func unixCase(t *testing.T, endpoint string) string {
	t.Helper()
	example := filepath.Join("..", "..", "examples", "acme")
	base, err := os.ReadFile(filepath.Join(example, "sdk.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	y := strings.Replace(string(base), "client:\n", "client:\n  endpoint: "+endpoint+"\n  tls: false\n", 1)
	y += "  python:\n    package: acme-shop\n    module: acme\n" +
		"  typescript:\n    package: \"@acme/shop\"\n" +
		"  rust:\n    crate: acme-shop\n"
	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, "sdk.yaml"), []byte(y), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(filepath.Join(tmp, "proto"), os.DirFS(filepath.Join(example, "proto"))); err != nil {
		t.Fatal(err)
	}
	imports := filepath.Join("..", "..", "testdata", "cases", "acme", "imports")
	if err := os.CopyFS(filepath.Join(tmp, "imports"), os.DirFS(imports)); err != nil {
		t.Fatal(err)
	}
	return tmp
}

func TestUnixEndpoint(t *testing.T) {
	for _, endpoint := range []string{"unix:///run/acme/api.sock", "unix:api.sock"} {
		dir := unixCase(t, endpoint)
		for lang, want := range map[string]struct{ path, line string }{
			"go":     {"internal/request/request.go", "const DefaultEndpoint = \"" + endpoint + "\""},
			"python": {"src/acme/_base.py", "DEFAULT_ENDPOINT = \"" + endpoint + "\""},
		} {
			files, err := run(t, dir, lang, "gapic=off")
			if err != nil {
				t.Fatalf("%s, %s: %v", lang, endpoint, err)
			}
			found := false
			for _, f := range files {
				if f.Path == want.path {
					found = strings.Contains(string(f.Content), want.line)
				}
			}
			if !found {
				t.Errorf("%s, %s: %s has no %s", lang, endpoint, want.path, want.line)
			}
		}
		for _, lang := range []string{"typescript", "rust"} {
			_, err := run(t, dir, lang, "gapic=off")
			if err == nil || !strings.Contains(err.Error(), "is a Unix socket") {
				t.Errorf("%s, %s: err = %v, want the Unix socket refused", lang, endpoint, err)
			}
		}
	}
	if _, err := run(t, unixCase(t, "unix://"), "go", "gapic=off"); err == nil || !strings.Contains(err.Error(), "no socket path") {
		t.Errorf("unix://: err = %v, want no socket path", err)
	}
}
