// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package ir

// fields.go turns kiln's messages, fields and enums into the API's.

import (
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
)

func (b *builder) addMessage(f *irv1.File, m *irv1.Message) {
	names := nesting(f.Package, m.Name)
	am := &Message{
		FullName: m.Name, Package: f.Package, File: f.Name,
		Name: names[0], Path: names[1:], ProtoName: lastName(m.Name),
		Resource: b.resourceByMsg[m.Name], Doc: m.Comment, Deprecated: isDeprecated(&m.Node),
	}
	if len(am.Path) == 0 {
		am.Path = nil
	}
	synthetic := map[string]bool{}
	for _, o := range m.Oneofs {
		if o.Synthetic {
			synthetic[o.Name] = true
		} else {
			am.Oneofs = append(am.Oneofs, o.Name)
		}
	}
	b.api.Messages = append(b.api.Messages, am)
	for i := range m.Fields {
		fd := &m.Fields[i]
		am.Fields = append(am.Fields, field(f.Syntax, fd, synthetic))
		if fd.Cardinality == "map" {
			b.api.Messages = append(b.api.Messages, mapEntry(f, am, fd))
		}
	}
}

// field is one field. kiln marks a proto3 optional field with a synthetic
// oneof. In proto2 and in an edition it resolves presence per field:
// cardinality "optional" is explicit presence (a required field carries the
// flag too, and is not optional), "singular" implicit; a field in a oneof
// carries neither. Only proto3 is read by the synthetic oneof instead, since
// kiln says "optional" for every proto3 message field.
func field(syntax string, fd *irv1.Field, synthetic map[string]bool) *Field {
	f := &Field{
		Name: lastName(fd.Name), JSONName: fd.JSONName, Number: int(fd.Number),
		Type: fd.Type, TypeName: fd.TypeName, Repeated: fd.Cardinality == "repeated",
		Doc: fd.Comment, Deprecated: isDeprecated(&fd.Node),
	}
	for _, bh := range fd.Behavior {
		f.Behaviors = append(f.Behaviors, strings.ToUpper(bh))
	}
	if r := fd.Reference; r != nil && (r.Type != "" || r.ChildType != "") {
		f.Reference = &Reference{Type: r.Type, ChildType: r.ChildType}
	}
	switch {
	case synthetic[fd.Oneof]:
		f.Optional = true
	case fd.Oneof != "":
		f.Oneof = fd.Oneof
	default:
		f.Optional = syntax != "proto3" && fd.Cardinality == "optional" && !fd.Required
	}
	if fd.Cardinality == "map" {
		f.Type, f.TypeName, f.Map = "map", "", true
		f.MapKey, f.MapValue = fd.MapKey, valueRef(fd)
	}
	return f
}

// valueRef is a map's value type: a message or enum full name, else the kind.
func valueRef(fd *irv1.Field) string {
	if fd.Type == "message" || fd.Type == "enum" {
		return fd.TypeName
	}
	return fd.Type
}

// mapEntry is the entry message of a map field, which kiln does not have:
// the key and value fields, as protoc names them.
func mapEntry(f *irv1.File, parent *Message, fd *irv1.Field) *Message {
	own := entryName(lastName(fd.Name))
	e := &Message{
		FullName: parent.FullName + "." + own, Package: f.Package, File: f.Name,
		Name: parent.Name, Path: append(append([]string(nil), parent.Path...), own),
		ProtoName: own, MapEntry: true,
	}
	// kiln has no entry messages, so no resolved presence for them: protoc
	// labels the key and value of a proto2 entry optional, and no others.
	opt := f.Syntax == "proto2"
	e.Fields = []*Field{
		{Name: "key", JSONName: "key", Number: 1, Type: fd.MapKey, Optional: opt},
		{Name: "value", JSONName: "value", Number: 2, Type: fd.Type, TypeName: fd.TypeName, Optional: opt},
	}
	return e
}

// entryName is protoc's name of a map field's entry message: the field name
// in CamelCase and "Entry".
func entryName(field string) string {
	var sb strings.Builder
	up := true
	for _, c := range field {
		switch {
		case c == '_':
			up = true
		case up && c >= 'a' && c <= 'z':
			sb.WriteRune(c - 'a' + 'A')
			up = false
		default:
			sb.WriteRune(c)
			up = false
		}
	}
	return sb.String() + "Entry"
}

func enum(f *irv1.File, e *irv1.Enum) *Enum {
	names := nesting(f.Package, e.Name)
	ae := &Enum{
		FullName: e.Name, Package: f.Package, File: f.Name,
		Name: names[0], Path: names[1:], ProtoName: lastName(e.Name),
		Doc: e.Comment, Deprecated: isDeprecated(&e.Node),
	}
	if len(ae.Path) == 0 {
		ae.Path = nil
	}
	for i := range e.Values {
		v := &e.Values[i]
		ae.Values = append(ae.Values, &EnumValue{Name: lastName(v.Name), Number: int(v.Number), Doc: v.Comment})
	}
	return ae
}
