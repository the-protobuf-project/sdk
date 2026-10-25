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
	"fmt"
	"sort"
	"strings"

	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/sdk/plugin/config"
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

func newTypeSet(api *ir.API, req *pluginpb.CodeGeneratorRequest, cfg *config.SDK) (*typeSet, error) {
	reg, err := protodesc.FileOptions{AllowUnresolvable: true}.NewFiles(&descriptorpb.FileDescriptorSet{File: req.GetProtoFile()})
	if err != nil {
		return nil, fmt.Errorf("sdk: typescript: descriptors: %w", err)
	}
	ts := &typeSet{reg: reg, name: map[string]string{}, api: api}
	taken := map[string]bool{}
	for _, r := range (Backend{}).Reserved(cfg) {
		taken[r] = true
	}
	for _, m := range api.Messages {
		n := joinName(m.Name, m.Path)
		ts.name[m.FullName] = n
		taken[n] = true
	}
	for _, e := range api.Enums {
		n := joinName(e.Name, e.Path)
		ts.name[e.FullName] = n
		taken[n] = true
	}
	api.Walk(func(s *ir.Service) { taken[s.TypeName] = true })

	// The google.* types the API reaches: from every API message's fields,
	// then from theirs.
	seen := map[string]bool{}
	var visit func(full string)
	visit = func(full string) {
		if seen[full] || !strings.HasPrefix(full, "google.") {
			return
		}
		seen[full] = true
		d, err := reg.FindDescriptorByName(protoreflect.FullName(full))
		if err != nil {
			return
		}
		ts.google = append(ts.google, d)
		if _, ok := wkt[full]; ok {
			for _, dep := range wktDeps[full] {
				visit(dep)
			}
			return
		}
		if md, ok := d.(protoreflect.MessageDescriptor); ok {
			for _, ref := range fieldRefs(md) {
				visit(ref)
			}
		}
	}
	for _, m := range api.Messages {
		md, err := reg.FindDescriptorByName(protoreflect.FullName(m.FullName))
		if err != nil {
			return nil, fmt.Errorf("sdk: typescript: %s is not in the descriptors", m.FullName)
		}
		for _, ref := range fieldRefs(md.(protoreflect.MessageDescriptor)) {
			visit(ref)
		}
	}
	sort.Slice(ts.google, func(i, j int) bool { return ts.google[i].FullName() < ts.google[j].FullName() })
	for _, d := range ts.google {
		full := string(d.FullName())
		if wkt[full] == "empty" {
			ts.name[full] = "Empty"
		}
		simple := joinName(nestedNames(d))
		n := simple
		if taken[n] {
			n = "Google" + simple
		}
		if taken[n] {
			n = "Google" + ir.Pascal(strings.TrimPrefix(string(d.ParentFile().Package()), "google.")) + simple
		}
		if taken[n] {
			return nil, fmt.Errorf("sdk: typescript: no free name for %s (%s and Google%s are taken)", full, simple, simple)
		}
		taken[n] = true
		ts.name[full] = n
	}
	return ts, nil
}

// joinName joins a type's name and nesting path with underscores:
// Book.State is Book_State.
func joinName(name string, path []string) string {
	return strings.Join(append([]string{name}, path...), "_")
}

// nestedNames is a descriptor's top-level name and its nesting below.
func nestedNames(d protoreflect.Descriptor) (string, []string) {
	var names []string
	for p := d; p != nil; p = p.Parent() {
		if _, ok := p.(protoreflect.FileDescriptor); ok {
			break
		}
		names = append([]string{string(p.Name())}, names...)
	}
	return names[0], names[1:]
}

// fieldRefs are the message and enum full names a message's fields name.
func fieldRefs(md protoreflect.MessageDescriptor) []string {
	var out []string
	for i := 0; i < md.Fields().Len(); i++ {
		fd := md.Fields().Get(i)
		if fd.IsMap() {
			fd = fd.MapValue()
		}
		switch {
		case fd.Message() != nil:
			out = append(out, string(fd.Message().FullName()))
		case fd.Enum() != nil:
			out = append(out, string(fd.Enum().FullName()))
		}
	}
	return out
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
