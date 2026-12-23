// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

// types.go names every type the SDK exports and spells the TypeScript type
// of every field.
//
// The types are the values the SDK hands back, exactly as google-gax
// produces them in both transports (protobuf.js toObject with keepCase:
// false, longs: String, enums: String, defaults: true, oneofs: true):
// fields in lowerCamelCase, 64-bit integers as decimal strings, enums as
// their value names, every scalar, list and map present, an unset message
// field null, a oneof's members present only when set, with a property
// naming the set member. Requests take PartialMessage<T> of the same types,
// so there is one type per message and nothing to convert.
//
// The API's messages and enums are named by the IR (collision-free under
// sdk.yaml's naming); the google.* types they use (well-known types,
// google.type …) get their simple name unless an API type, a name the SDK
// reserves or another google type has it, then a "Google" prefix.

import (
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"

	"github.com/the-protobuf-project/sdk/plugin/ir"
)

// wkt are the well-known types whose TypeScript shape the SDK writes by hand
// (with helpers), by full name.
var wkt = map[string]string{
	"google.protobuf.Timestamp":   "timestamp",
	"google.protobuf.Duration":    "duration",
	"google.protobuf.FieldMask":   "fieldmask",
	"google.protobuf.Struct":      "struct",
	"google.protobuf.Value":       "value",
	"google.protobuf.ListValue":   "listvalue",
	"google.protobuf.NullValue":   "nullvalue",
	"google.protobuf.Any":         "any",
	"google.protobuf.Empty":       "empty",
	"google.protobuf.DoubleValue": "wrapper:number",
	"google.protobuf.FloatValue":  "wrapper:number",
	"google.protobuf.Int64Value":  "wrapper:string",
	"google.protobuf.UInt64Value": "wrapper:string",
	"google.protobuf.Int32Value":  "wrapper:number",
	"google.protobuf.UInt32Value": "wrapper:number",
	"google.protobuf.BoolValue":   "wrapper:boolean",
	"google.protobuf.StringValue": "wrapper:string",
	"google.protobuf.BytesValue":  "wrapper:Uint8Array",
}

// wktDeps are the well-known types a hand-written one refers to.
var wktDeps = map[string][]string{
	"google.protobuf.Struct":    {"google.protobuf.Value"},
	"google.protobuf.Value":     {"google.protobuf.Struct", "google.protobuf.ListValue", "google.protobuf.NullValue"},
	"google.protobuf.ListValue": {"google.protobuf.Value"},
}

// typeSet is every type the SDK exports.
type typeSet struct {
	reg *protoregistry.Files
	// name maps a message or enum full name to its TypeScript name.
	name map[string]string
	// google are the google.* types the API's types reach, sorted by full
	// name.
	google []protoreflect.Descriptor
	api    *ir.API
}

// message is a message's descriptor.
func (ts *typeSet) message(full string) protoreflect.MessageDescriptor {
	d, err := ts.reg.FindDescriptorByName(protoreflect.FullName(full))
	if err != nil {
		return nil
	}
	md, _ := d.(protoreflect.MessageDescriptor)
	return md
}

// tsName is the TypeScript name of a message or enum.
func (ts *typeSet) tsName(full string) string {
	if n, ok := ts.name[full]; ok {
		return n
	}
	return "unknown /* " + full + " */"
}

// elemType is the type of one value of a field (a list element, a map value).
func (ts *typeSet) elemType(fd protoreflect.FieldDescriptor) string {
	switch {
	case fd.Message() != nil:
		return ts.tsName(string(fd.Message().FullName()))
	case fd.Enum() != nil:
		return ts.tsName(string(fd.Enum().FullName()))
	}
	return scalar(fd.Kind())
}

// fieldType is a field's TypeScript type and whether the property is
// optional (absent unless set: oneof members and proto3 optional fields).
func (ts *typeSet) fieldType(fd protoreflect.FieldDescriptor) (string, bool) {
	switch {
	case fd.IsMap():
		return "Record<string, " + ts.elemType(fd.MapValue()) + ">", false
	case fd.IsList():
		e := ts.elemType(fd)
		return e + "[]", false
	}
	t := ts.elemType(fd)
	if fd.ContainingOneof() != nil {
		return t, true
	}
	if fd.Message() != nil {
		return t + " | null", false
	}
	return t, false
}
