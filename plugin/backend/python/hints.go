// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package python

import (
	"fmt"
	"path"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/ir"
)

// pyTypeName is an API message's or enum's Python name from the package
// root: "Book", or "Book.State" for a nested one.
func pyTypeName(m *ir.Message) string { return strings.Join(append([]string{m.Name}, m.Path...), ".") }

func pyEnumName(e *ir.Enum) string { return strings.Join(append([]string{e.Name}, e.Path...), ".") }

func scalarHint(kind string) string {
	switch kind {
	case "string":
		return "str"
	case "bytes":
		return "bytes"
	case "bool":
		return "bool"
	case "double", "float":
		return "float"
	case "int32", "int64", "uint32", "uint64", "sint32", "sint64", "fixed32", "fixed64", "sfixed32", "sfixed64":
		return "int"
	}
	return "Any"
}

// wkt are the hints of the well-known types proto-plus marshals to Python
// values.
var wkt = map[string]string{
	"google.protobuf.Timestamp":   "datetime.datetime | google.protobuf.timestamp_pb2.Timestamp",
	"google.protobuf.Duration":    "datetime.timedelta | google.protobuf.duration_pb2.Duration",
	"google.protobuf.Struct":      "Mapping[str, Any] | google.protobuf.struct_pb2.Struct",
	"google.protobuf.Value":       "Any",
	"google.protobuf.ListValue":   "Sequence[Any] | google.protobuf.struct_pb2.ListValue",
	"google.protobuf.BoolValue":   "bool",
	"google.protobuf.StringValue": "str",
	"google.protobuf.BytesValue":  "bytes",
	"google.protobuf.DoubleValue": "float",
	"google.protobuf.FloatValue":  "float",
	"google.protobuf.Int32Value":  "int",
	"google.protobuf.Int64Value":  "int",
	"google.protobuf.UInt32Value": "int",
	"google.protobuf.UInt64Value": "int",
}

// typeHint is the hint of one value of a message or enum type full.
func (g *gen) typeHint(kind, full string) (string, error) {
	switch kind {
	case "message":
		if m := g.api.Message(full); m != nil {
			return pyTypeName(m), nil
		}
		if h, ok := wkt[full]; ok {
			return h, nil
		}
		return g.pb2Name(full)
	case "enum":
		if e := g.api.Enum(full); e != nil {
			return pyEnumName(e), nil
		}
		return "int", nil
	}
	return scalarHint(kind), nil
}

// pb2Name is the dotted name of a type outside the API in its protoc
// _pb2 module: google.type.Date is google.type.date_pb2.Date.
func (g *gen) pb2Name(full string) (string, error) {
	d, ok := g.protoFiles[full]
	if !ok {
		return "", fmt.Errorf("type %s is in no file of the request", full)
	}
	mod := strings.TrimSuffix(d.file, ".proto")
	mod = strings.ReplaceAll(path.Dir(mod), "/", ".") + "." + path.Base(mod) + "_pb2"
	return mod + "." + strings.TrimPrefix(full, d.pkg+"."), nil
}

func (g *gen) fieldHint(f *ir.Field) (string, error) {
	if f.Map {
		k := scalarHint(f.MapKey)
		val, err := g.mapValueHint(f.MapValue)
		if err != nil {
			return "", err
		}
		return "Mapping[" + k + ", " + val + "]", nil
	}
	h, err := g.typeHint(f.Type, f.TypeName)
	if err != nil {
		return "", err
	}
	if f.Repeated {
		return "Sequence[" + h + "]", nil
	}
	return h, nil
}

func (g *gen) mapValueHint(v string) (string, error) {
	if !strings.Contains(v, ".") {
		return scalarHint(v), nil
	}
	if g.api.Enum(v) != nil {
		return g.typeHint("enum", v)
	}
	if _, ok := g.protoFiles[v]; ok && g.api.Message(v) == nil && g.api.Enum(v) == nil {
		// An enum or message outside the API.
		if _, isWKT := wkt[v]; !isWKT {
			if h, err := g.pb2Name(v); err == nil {
				return h, nil
			}
		}
	}
	return g.typeHint("message", v)
}
