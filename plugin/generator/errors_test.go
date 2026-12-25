// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator_test

// errors_test.go covers one error reason in two domains: both would get
// one sentinel name, which the IR refuses; errors.rename keyed
// domain/reason renames one domain's reason only.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// inventoryErrors gives acme.inventory.v1 its own domain with the shop's
// BOOK_LENT reason.
const inventoryErrors = `syntax = "proto3";

package acme.inventory.v1;

import "service/v1/annotations.proto";

option go_package = "example.com/acme/inventory/v1;inventoryv1";

// The reasons the inventory returns.
enum ErrorReason {
  option (service.v1.error_domain) = {domain: "inventory.acme.example"};

  // Unset; never returned.
  ERROR_REASON_UNSPECIFIED = 0;

  // Every copy of the book is lent out.
  ERROR_REASON_BOOK_LENT = 1 [(service.v1.error_reason) = {code: "FAILED_PRECONDITION"}];
}
`

func TestErrorReasonInTwoDomains(t *testing.T) {
	example := filepath.Join("..", "..", "examples", "acme")
	base, err := os.ReadFile(filepath.Join(example, "sdk.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct{ name, errors, want string }{
		{"no rename", "", "rename one, by domain/reason:\n  errors:\n    rename:\n      shop.acme.example/BOOK_LENT: <Name>"},
		{"bare reason renames both", "errors:\n  rename: {BOOK_LENT: Lent}\n", "both become sentinel Lent"},
		{"domain/reason", "errors:\n  rename: {inventory.acme.example/BOOK_LENT: AllLent}\n", ""},
		{"domain/reason wins", "errors:\n  rename: {BOOK_LENT: Lent, inventory.acme.example/BOOK_LENT: AllLent}\n", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmp := t.TempDir()
			if err := os.WriteFile(filepath.Join(tmp, "sdk.yaml"), append(base, tt.errors...), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.CopyFS(filepath.Join(tmp, "proto"), os.DirFS(filepath.Join(example, "proto"))); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(tmp, "proto", "acme", "inventory", "v1", "errors.proto"), []byte(inventoryErrors), 0o644); err != nil {
				t.Fatal(err)
			}
			imports := filepath.Join("..", "..", "testdata", "cases", "acme", "imports")
			if err := os.CopyFS(filepath.Join(tmp, "imports"), os.DirFS(imports)); err != nil {
				t.Fatal(err)
			}
			files, err := run(t, tmp, "ir", "gapic=off")
			if tt.want != "" {
				if err == nil || !strings.Contains(err.Error(), tt.want) {
					t.Fatalf("err = %v, want one containing %q", err, tt.want)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var api struct {
				Errors []struct {
					Domain  string
					Reasons []struct{ Reason, Name string }
				}
			}
			if err := json.Unmarshal(files[0].Content, &api); err != nil {
				t.Fatal(err)
			}
			got := map[string]string{}
			for _, d := range api.Errors {
				for _, r := range d.Reasons {
					got[d.Domain+"/"+r.Reason] = r.Name
				}
			}
			shop := "BookLent"
			if strings.Contains(tt.errors, "BOOK_LENT: Lent") {
				shop = "Lent"
			}
			if got["shop.acme.example/BOOK_LENT"] != shop || got["inventory.acme.example/BOOK_LENT"] != "AllLent" {
				t.Errorf("sentinel names %v, want shop %s and inventory AllLent", got, shop)
			}
		})
	}
}
