// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package sdkcmd

import (
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/pluginpb"
)

// contextField is the number of the request field that carries kiln's
// Context (abi/go/pluginv1.Attachment.kiln_context).
const contextField protowire.Number = 536870911

// withoutContext returns req without kiln's Context, so that what the plugin
// forwards to a GAPIC program or to librarian is the request protoc sends,
// byte for byte, whoever runs the plugin. Other unknown fields stay.
//
// TEMPORARY: abi/go v0.4.2 has the remover only in plugintest.Detach, which
// needs a testing.TB and drops every unknown field. Drop this when abi/go
// exports one (kiln gap: a plugin that forwards its request cannot remove
// the Context without it).
func withoutContext(req *pluginpb.CodeGeneratorRequest) *pluginpb.CodeGeneratorRequest {
	unknown := req.ProtoReflect().GetUnknown()
	var kept []byte
	for b := unknown; len(b) > 0; {
		num, typ, n := protowire.ConsumeTag(b)
		if n < 0 {
			return req // not well formed: leave it as it came
		}
		m := protowire.ConsumeFieldValue(num, typ, b[n:])
		if m < 0 {
			return req
		}
		if num != contextField {
			kept = append(kept, b[:n+m]...)
		}
		b = b[n+m:]
	}
	if len(kept) == len(unknown) {
		return req
	}
	out := proto.Clone(req).(*pluginpb.CodeGeneratorRequest)
	out.ProtoReflect().SetUnknown(kept)
	return out
}
