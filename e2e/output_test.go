// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package e2e_test

import (
	"encoding/json"
	"os"
	"path"
	"strings"
	"testing"

	"github.com/bazelbuild/rules_go/go/runfiles"
)

// read returns the text of the file named FILE in the runfiles paths that the
// environment variable env lists.
func read(t *testing.T, env, file string) string {
	t.Helper()
	for _, rloc := range strings.Fields(os.Getenv(env)) {
		if path.Base(rloc) != path.Base(file) || !strings.HasSuffix(rloc, file) {
			continue
		}
		p, err := runfiles.Rlocation(rloc)
		if err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if len(b) == 0 {
			t.Fatalf("%s is empty", file)
		}
		return string(b)
	}
	t.Fatalf("%s has no %s: %q", env, file, os.Getenv(env))
	return ""
}

// TestIR: lang=ir wrote the API graph, as JSON, and it holds the API.
func TestIR(t *testing.T) {
	text := read(t, "IR_FILES", "ir/ir.json")
	if !json.Valid([]byte(text)) {
		t.Fatal("ir.json is not JSON")
	}
	for _, want := range []string{"ShelfService", "GetShelf", "ListShelves"} {
		if !strings.Contains(text, want) {
			t.Errorf("ir.json does not mention %s", want)
		}
	}
}

// TestGo: lang=go with gapic=off wrote the SDK repository: the module of
// sdk.yaml, the client, the service of the API and its Go code.
func TestGo(t *testing.T) {
	if mod := read(t, "GO_FILES", "go/go.mod"); !strings.Contains(mod, "module example.com/library-go") {
		t.Errorf("go.mod is not the module of sdk.yaml:\n%s", mod)
	}
	shelves := read(t, "GO_FILES", "go/service/shelves.go")
	for _, want := range []string{"package service", "GetShelf", "ListShelves"} {
		if !strings.Contains(shelves, want) {
			t.Errorf("service/shelves.go does not hold %q", want)
		}
	}
	for _, f := range []string{"go/README.md", "go/service/client.go", "go/pb/librarypb/library.pb.go", "go/pb/librarypb/resource_names.go"} {
		read(t, "GO_FILES", f)
	}
}
