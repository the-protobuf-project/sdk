// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package sdkcmd

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/kiln/abi/go/pluginv1"
	"github.com/the-protobuf-project/sdk/internal/testproto"
)

// contextField is the number of the request field that carries kiln's
// Context (abi/go/pluginv1.Attachment.kiln_context).
const contextField protowire.Number = 536870911

// request is what protoc sends for the acme example with the parameter and
// the sdk.yaml of lang (examples/acme's for ""): the descriptors of
// examples/acme/proto and no Context.
func request(t *testing.T, param, lang string) []byte {
	t.Helper()
	dir := filepath.Join(root(), "examples", "acme", "proto")
	var module []string
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".proto") {
			rel, _ := filepath.Rel(dir, p)
			module = append(module, filepath.ToSlash(rel))
		}
		return nil
	})
	cfg := filepath.Join(root(), "examples", "acme", "sdk.yaml")
	if lang != "" {
		cfg = filepath.Join(root(), "testdata", lang, "acme", "sdk.yaml")
	}
	param += ",config=" + cfg
	req, err := testproto.Request(dir, []string{filepath.Join(root(), "testdata", "cases", "acme", "imports")}, module, param)
	if err != nil {
		t.Fatal(err)
	}
	b, err := proto.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// attach adds kiln's Context for the request to its encoding, as kiln does:
// the build reads the graph and the facts from it.
func attach(t *testing.T, req []byte) []byte {
	t.Helper()
	r := &pluginpb.CodeGeneratorRequest{}
	if err := proto.Unmarshal(req, r); err != nil {
		t.Fatal(err)
	}
	g, err := plugin.NewGen(r)
	if err != nil {
		t.Fatal(err)
	}
	c, err := g.Context()
	if err != nil {
		t.Fatal(err)
	}
	a, err := proto.Marshal(&pluginv1.Attachment{KilnContext: c})
	if err != nil {
		t.Fatal(err)
	}
	return append(append([]byte(nil), req...), a...)
}

func respond(t *testing.T, req []byte) *pluginpb.CodeGeneratorResponse {
	t.Helper()
	var out bytes.Buffer
	if err := serve(bytes.NewReader(req), &out, "test"); err != nil {
		t.Fatal(err)
	}
	resp := &pluginpb.CodeGeneratorResponse{}
	if err := proto.Unmarshal(out.Bytes(), resp); err != nil {
		t.Fatal(err)
	}
	return resp
}

// TestForwardedRequest: what the plugin sends a GAPIC program is the same
// bytes whether kiln attached its Context to the request or protoc did not.
// The Python and TypeScript backends send their request cut down; the Go
// backend builds its own, and the Rust one sends librarian a descriptor set.
func TestForwardedRequest(t *testing.T) {
	if _, err := plugin.FindKiln(); err != nil {
		t.Skip("a request without a Context needs kiln: ", err)
	}
	stub := filepath.Join(t.TempDir(), "gapic-stub")
	if err := os.WriteFile(stub, []byte("#!/bin/sh\ncat >> \"$STUB_OUT\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, lang := range []string{"python", "typescript"} {
		t.Run(lang, func(t *testing.T) {
			forwarded := func(req []byte) []byte {
				out := filepath.Join(t.TempDir(), "forwarded")
				t.Setenv("STUB_OUT", out)
				respond(t, req)
				b, err := os.ReadFile(out)
				if err != nil || len(b) == 0 {
					t.Fatalf("the plugin sent the GAPIC stub nothing: %v", err)
				}
				return b
			}
			bare := request(t, "lang="+lang+",gapic="+stub, lang)
			attached := attach(t, bare)
			if !bytes.Contains(attached, protowire.AppendTag(nil, contextField, protowire.BytesType)) || len(attached) == len(bare) {
				t.Fatal("the test request holds no Context")
			}
			if with, without := forwarded(attached), forwarded(bare); !bytes.Equal(with, without) {
				t.Errorf("forwarded %d bytes with a Context and %d without: they differ", len(with), len(without))
			}
		})
	}
}

// TestNoKiln: under protoc or buf with no kiln to run, the error says kiln
// must be installed, and how.
func TestNoKiln(t *testing.T) {
	t.Setenv(plugin.KilnEnv, "")
	t.Setenv("PATH", t.TempDir())
	resp := respond(t, request(t, "lang=ir", ""))
	for _, want := range []string{"kiln", "is not installed", "install it", "brew install --cask the-protobuf-project/tap/kiln", "set KILN to its path"} {
		if !strings.Contains(resp.GetError(), want) {
			t.Errorf("error = %q, want it to hold %q", resp.GetError(), want)
		}
	}
	if len(resp.File) != 0 {
		t.Errorf("wrote %d files with no kiln", len(resp.File))
	}
}

// TestResponseDeclaresEditions: the response declares proto3 optional and
// editions support, from proto2 through edition 2024, so protoc, buf and kiln
// run the plugin on a file of any of them.
func TestResponseDeclaresEditions(t *testing.T) {
	for _, req := range [][]byte{attach(t, request(t, "lang=ir", "")), attach(t, request(t, "lang=nosuch", ""))} {
		resp := respond(t, req)
		want := uint64(pluginpb.CodeGeneratorResponse_FEATURE_PROTO3_OPTIONAL | pluginpb.CodeGeneratorResponse_FEATURE_SUPPORTS_EDITIONS)
		if resp.GetSupportedFeatures() != want {
			t.Errorf("supported_features = %d, want %d (proto3 optional and editions)", resp.GetSupportedFeatures(), want)
		}
		if resp.GetMinimumEdition() != int32(descriptorpb.Edition_EDITION_PROTO2) || resp.GetMaximumEdition() != int32(descriptorpb.Edition_EDITION_2024) {
			t.Errorf("editions = %v..%v, want EDITION_PROTO2..EDITION_2024", resp.MinimumEdition, resp.MaximumEdition)
		}
	}
}
