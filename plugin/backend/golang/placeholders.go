// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

import (
	"strings"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// wellKnown are values for the well-known and common Google types.
var wellKnown = map[string]string{
	"google.protobuf.Timestamp": "timestamppb.Now()",
	"google.protobuf.Duration":  "durationpb.New(30 * time.Minute)",
	"google.protobuf.Struct":    `structpb.NewStringValue("value").GetStructValue()`,
	"google.protobuf.Value":     `structpb.NewStringValue("value")`,
	"google.type.Interval":      "&interval.Interval{StartTime: timestamppb.Now(), EndTime: timestamppb.New(time.Now().Add(time.Hour))}",
	"google.type.Date":          "&date.Date{Year: 2026, Month: 1, Day: 31}",
	"google.type.TimeZone":      `&datetime.TimeZone{Id: "Europe/London"}`,
}

// placeholder is an example value of a field for snippets.
func (g *gen) placeholder(f *protogen.Field, depth int) string {
	switch {
	case f.Desc.IsMap():
		k, v := f.Message.Fields[0], f.Message.Fields[1]
		return g.fieldGoType(f) + "{" + g.scalar(k, "key") + ": " + g.elem(v, depth) + "}"
	case f.Desc.IsList():
		if f.Desc.Kind() == protoreflect.MessageKind {
			return g.fieldGoType(f) + "{" + strings.TrimPrefix(g.elem(f, depth), "&"+strings.TrimPrefix(strings.TrimPrefix(g.fieldGoType(f), "[]"), "*")) + "}"
		}
		return g.fieldGoType(f) + "{" + g.elem(f, depth) + "}"
	}
	return g.elem(f, depth)
}

// elem is a value of one element of f.
func (g *gen) elem(f *protogen.Field, depth int) string {
	switch f.Desc.Kind() {
	case protoreflect.MessageKind, protoreflect.GroupKind:
		if v, ok := wellKnown[string(f.Message.Desc.FullName())]; ok {
			return v
		}
		if f.Message.Desc.FullName() == "google.protobuf.FieldMask" {
			return `&fieldmaskpb.FieldMask{Paths: []string{"display_name"}}`
		}
		t := "&" + g.qualified(f.Message.GoIdent)
		if depth > 2 {
			return t + "{}"
		}
		return t + g.literal(f.Message, nil, depth, nil)
	case protoreflect.EnumKind:
		for _, v := range f.Enum.Values {
			if v.Desc.Number() != 0 {
				return g.qualified(v.GoIdent)
			}
		}
		return g.qualified(f.Enum.Values[0].GoIdent)
	}
	return g.scalar(f, kebab(string(f.Desc.Name())))
}

// scalar is a value of a scalar field; text is what a string holds when the
// field names no resource.
func (g *gen) scalar(f *protogen.Field, text string) string {
	switch f.Desc.Kind() {
	case protoreflect.StringKind:
		if p := g.examplePattern(f); p != "" {
			return `"` + p + `"`
		}
		return `"` + text + `"`
	case protoreflect.BoolKind:
		return "true"
	case protoreflect.BytesKind:
		return `[]byte("` + text + `")`
	case protoreflect.FloatKind, protoreflect.DoubleKind:
		return "1.5"
	}
	return "1"
}
