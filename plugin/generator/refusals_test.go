// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/sdk/plugin/config"
)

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
			_, err := run(t, tmp, lang, "gapic=off")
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
