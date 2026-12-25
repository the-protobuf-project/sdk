// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package ir

// fieldpath.go walks the field paths of an HTTP rule over kiln's messages.

import (
	"fmt"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
)

// resolveField is the field a dotted path names from message m. Every step but
// the last must be a singular message: a repeated one has no single value to
// descend into.
func resolveField(k *kiln, m *irv1.Message, parts []string) (*irv1.Field, error) {
	var f *irv1.Field
	for i, name := range parts {
		if m == nil {
			return nil, fmt.Errorf("%q is not a message, so %q cannot be reached through it",
				strings.Join(parts[:i], "."), strings.Join(parts, "."))
		}
		if f = fieldNamed(m, name); f == nil {
			return nil, fmt.Errorf("message %s has no field %q", m.Name, name)
		}
		if i == len(parts)-1 {
			break
		}
		if f.Cardinality == "repeated" {
			return nil, fmt.Errorf("field %q is repeated, so %q cannot be reached through it", name, strings.Join(parts, "."))
		}
		// A well-known type is a leaf: protojson does not spell its fields.
		m = nil
		if typeName(f) == "message" && f.Cardinality != "map" && !wellKnown[f.TypeName] {
			m = k.msgs[f.TypeName]
		}
	}
	return f, nil
}

// typeName is what a diagnostic calls the type of a field: its proto spelling,
// "map" for a map, and "message" also for a group.
func typeName(f *irv1.Field) string {
	switch {
	case f.Cardinality == "map":
		return "map"
	case f.Type == "group":
		return "message"
	}
	return f.Type
}

// pathBindable is whether a path segment can be parsed into the field: not a
// map, and a message only where protojson spells it as a bare string.
func pathBindable(f *irv1.Field) bool {
	switch typeName(f) {
	case "map":
		return false
	case "message":
		return stringLike[f.TypeName]
	}
	return true
}

// stringLike are the well-known messages that protojson writes as one string
// or as the scalar a wrapper wraps.
var stringLike = map[string]bool{
	"google.protobuf.Timestamp": true, "google.protobuf.Duration": true, "google.protobuf.FieldMask": true,
	"google.protobuf.DoubleValue": true, "google.protobuf.FloatValue": true,
	"google.protobuf.Int64Value": true, "google.protobuf.UInt64Value": true,
	"google.protobuf.Int32Value": true, "google.protobuf.UInt32Value": true,
	"google.protobuf.BoolValue": true, "google.protobuf.StringValue": true, "google.protobuf.BytesValue": true,
}

// wellKnown are the messages a path cannot descend into.
var wellKnown = map[string]bool{
	"google.protobuf.Any": true, "google.protobuf.Struct": true, "google.protobuf.Value": true,
	"google.protobuf.ListValue": true, "google.protobuf.NullValue": true, "google.protobuf.Empty": true,
	"google.api.HttpBody": true, "google.longrunning.Operation": true,
	"google.protobuf.Timestamp": true, "google.protobuf.Duration": true, "google.protobuf.FieldMask": true,
	"google.protobuf.DoubleValue": true, "google.protobuf.FloatValue": true,
	"google.protobuf.Int64Value": true, "google.protobuf.UInt64Value": true,
	"google.protobuf.Int32Value": true, "google.protobuf.UInt32Value": true,
	"google.protobuf.BoolValue": true, "google.protobuf.StringValue": true, "google.protobuf.BytesValue": true,
}
