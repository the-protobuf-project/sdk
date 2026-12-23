// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

import (
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// jsName is a field's name as protobuf.js (keepCase: false) spells it:
// an underscore followed by a lower-case letter that is followed by a
// lower-case letter or the end becomes that letter upper-cased.
func jsName(proto string) string {
	if proto == "" {
		return proto
	}
	var b strings.Builder
	b.WriteByte(proto[0])
	for i := 1; i < len(proto); i++ {
		c := proto[i]
		if c == '_' && i+1 < len(proto) && isLower(proto[i+1]) && (i+2 == len(proto) || isLower(proto[i+2])) {
			b.WriteByte(proto[i+1] - 'a' + 'A')
			i++
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

func isLower(c byte) bool { return c >= 'a' && c <= 'z' }

// scalar is a scalar kind's TypeScript type.
func scalar(k protoreflect.Kind) string {
	switch k {
	case protoreflect.StringKind:
		return "string"
	case protoreflect.BoolKind:
		return "boolean"
	case protoreflect.BytesKind:
		return "Uint8Array"
	case protoreflect.Int64Kind, protoreflect.Uint64Kind, protoreflect.Sint64Kind,
		protoreflect.Fixed64Kind, protoreflect.Sfixed64Kind:
		return "string"
	}
	return "number"
}
