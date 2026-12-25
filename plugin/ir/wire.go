// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package ir

// wire.go reads the options kiln carries as wire bytes, and holds what the
// error reasons are checked against.

import (
	"google.golang.org/protobuf/encoding/protowire"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
)

func appendUnique(xs []string, x string) []string {
	for _, y := range xs {
		if y == x {
			return xs
		}
	}
	return append(xs, x)
}

// wireOption is the wire bytes of the option with that number. Repeated
// occurrences of a message option merge.
func wireOption(opts []irv1.Option, num int32) ([]byte, bool) {
	var out []byte
	found := false
	for _, o := range opts {
		if o.Number == num {
			out, found = append(out, o.Value...), true
		}
	}
	return out, found
}

// wireFields decodes a flat message of string, varint and bool fields into
// strings and integers by number.
func wireFields(b []byte) (map[protowire.Number]string, map[protowire.Number]uint64) {
	strs, ints := map[protowire.Number]string{}, map[protowire.Number]uint64{}
	for len(b) > 0 {
		n, typ, l := protowire.ConsumeTag(b)
		if l < 0 {
			return strs, ints
		}
		b = b[l:]
		switch typ {
		case protowire.BytesType:
			v, l := protowire.ConsumeBytes(b)
			if l < 0 {
				return strs, ints
			}
			strs[n] = string(v)
			b = b[l:]
		case protowire.VarintType:
			v, l := protowire.ConsumeVarint(b)
			if l < 0 {
				return strs, ints
			}
			ints[n] = v
			b = b[l:]
		default:
			l = protowire.ConsumeFieldValue(n, typ, b)
			if l < 0 {
				return strs, ints
			}
			b = b[l:]
		}
	}
	return strs, ints
}

var detailKinds = map[uint64]string{1: "BadRequest", 2: "ResourceInfo", 3: "PreconditionFailure"}

// rpcCodes are the google.rpc.Code names an error reason may use.
var rpcCodes = map[string]bool{
	"CANCELLED": true, "UNKNOWN": true, "INVALID_ARGUMENT": true, "DEADLINE_EXCEEDED": true,
	"NOT_FOUND": true, "ALREADY_EXISTS": true, "PERMISSION_DENIED": true, "RESOURCE_EXHAUSTED": true,
	"FAILED_PRECONDITION": true, "ABORTED": true, "OUT_OF_RANGE": true, "UNIMPLEMENTED": true,
	"INTERNAL": true, "UNAVAILABLE": true, "DATA_LOSS": true, "UNAUTHENTICATED": true,
}
