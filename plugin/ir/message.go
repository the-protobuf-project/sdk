// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Messages, fields, enums and their lookups.

package ir

// Message is a message type.
type Message struct {
	// FullName is the proto full name; Package and File where it is
	// declared.
	FullName string `json:"full_name"`
	Package  string `json:"package"`
	File     string `json:"file"`
	// Name is the collision-free SDK name of the top-level type this one is
	// (or is nested in); Path is its nesting below that, empty for top-level:
	// Hold.Window has Name "Hold" and Path ["Window"]. Backends join them as
	// their language does (Go: Hold_Window).
	Name string   `json:"name"`
	Path []string `json:"path,omitempty"`
	// ProtoName is the simple proto name.
	ProtoName string `json:"proto_name"`
	// Resource is the resource type this message is, if any.
	Resource string `json:"resource,omitempty"`
	// MapEntry marks a synthesized map entry message.
	MapEntry bool `json:"map_entry,omitempty"`

	Fields []*Field `json:"fields"`
	Oneofs []string `json:"oneofs,omitempty"`

	Doc        string `json:"doc,omitempty"`
	Deprecated bool   `json:"deprecated,omitempty"`
}

// Field is one message field.
type Field struct {
	// Name is the proto name ("page_size"); JSONName its JSON name.
	Name     string `json:"name"`
	JSONName string `json:"json_name"`
	Number   int    `json:"number"`
	// Type is the scalar kind ("string", "int32", "bool", "bytes", "double"
	// …), "message" or "enum"; TypeName the message or enum full name.
	Type     string `json:"type"`
	TypeName string `json:"type_name,omitempty"`
	// Repeated, Map (with MapKey/MapValue kinds or full names), Optional
	// (proto3 optional), Oneof (the oneof's name).
	Repeated bool   `json:"repeated,omitempty"`
	Map      bool   `json:"map,omitempty"`
	MapKey   string `json:"map_key,omitempty"`
	MapValue string `json:"map_value,omitempty"`
	Optional bool   `json:"optional,omitempty"`
	Oneof    string `json:"oneof,omitempty"`
	// Behaviors are google.api.field_behavior values: REQUIRED,
	// OUTPUT_ONLY, INPUT_ONLY, IMMUTABLE, OPTIONAL, IDENTIFIER …
	Behaviors []string `json:"behaviors,omitempty"`
	// Reference is the google.api.resource_reference: Type or ChildType.
	Reference *Reference `json:"reference,omitempty"`

	Doc        string `json:"doc,omitempty"`
	Deprecated bool   `json:"deprecated,omitempty"`
}

// Reference is a field's google.api.resource_reference.
type Reference struct {
	Type      string `json:"type,omitempty"`
	ChildType string `json:"child_type,omitempty"`
}

// Enum is an enum type.
type Enum struct {
	FullName  string       `json:"full_name"`
	Package   string       `json:"package"`
	File      string       `json:"file"`
	Name      string       `json:"name"`
	Path      []string     `json:"path,omitempty"`
	ProtoName string       `json:"proto_name"`
	Values    []*EnumValue `json:"values"`

	Doc        string `json:"doc,omitempty"`
	Deprecated bool   `json:"deprecated,omitempty"`
}

// EnumValue is one enum value.
type EnumValue struct {
	Name   string `json:"name"`
	Number int    `json:"number"`
	Doc    string `json:"doc,omitempty"`
}

// Field looks up a field of a message by proto name.
func (m *Message) Field(name string) *Field {
	for _, f := range m.Fields {
		if f.Name == name {
			return f
		}
	}
	return nil
}

// Has reports whether the field has the field behavior b ("REQUIRED").
func (f *Field) Has(b string) bool {
	for _, x := range f.Behaviors {
		if x == b {
			return true
		}
	}
	return false
}
