// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package sdkcmd

import (
	"testing"

	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/pluginpb"
)

// TestWithoutContext: only kiln's field is taken out; another unknown field
// stays, and the request given is not changed.
func TestWithoutContext(t *testing.T) {
	var unknown []byte
	unknown = protowire.AppendTag(unknown, 100, protowire.VarintType)
	unknown = protowire.AppendVarint(unknown, 7)
	other := append([]byte(nil), unknown...)
	unknown = protowire.AppendTag(unknown, contextField, protowire.BytesType)
	unknown = protowire.AppendBytes(unknown, []byte("context"))
	req := &pluginpb.CodeGeneratorRequest{Parameter: proto.String("lang=go")}
	req.ProtoReflect().SetUnknown(unknown)

	got := withoutContext(req)
	if g := string(got.ProtoReflect().GetUnknown()); g != string(other) {
		t.Errorf("unknown fields = %x, want %x", g, other)
	}
	if g := string(req.ProtoReflect().GetUnknown()); g != string(unknown) {
		t.Error("withoutContext changed the request it was given")
	}
	if got.GetParameter() != "lang=go" {
		t.Errorf("parameter = %q", got.GetParameter())
	}
	plain := &pluginpb.CodeGeneratorRequest{Parameter: proto.String("x")}
	if withoutContext(plain) != plain {
		t.Error("a request with no Context is copied")
	}
}
