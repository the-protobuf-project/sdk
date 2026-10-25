// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package ir

import (
	"regexp"
	"strings"
)

// Value is an example value of a field, in no language: what the backends
// render in snippets and docs. A request's sample sets its REQUIRED fields,
// resource names from the patterns they refer to, and messages' own REQUIRED
// fields in turn.
type Value struct {
	// Kind is "string", "bytes", "bool", "int" (32-bit and smaller),
	// "int64" (64-bit, which JSON carries as a string), "float", "enum",
	// "message", "list" or "map", or one of the well-known kinds:
	// "timestamp" (now), "duration" (30 minutes), "interval" (the next
	// hour), "fieldmask", "struct".
	Kind string
	// Text is a string's or bytes' text, an enum value's name, or a
	// field mask's first path.
	Text string
	// Type is a message's or enum's full name.
	Type string
	// Fields are a message's set fields, in field order.
	Fields []*FieldValue
	// Items are a list's elements, or a map's one value (keyed "key").
	Items []*Value
}

// FieldValue is one set field of a message Value.
type FieldValue struct {
	Field *Field
	Value *Value
}

// wellKnownKinds are the message types a Value renders as a kind of its own.
var wellKnownKinds = map[string]string{
	"google.protobuf.Timestamp": "timestamp",
	"google.protobuf.Duration":  "duration",
	"google.protobuf.FieldMask": "fieldmask",
	"google.protobuf.Struct":    "struct",
	"google.type.Interval":      "interval",
}

var pathVariable = regexp.MustCompile(`\{([a-z0-9_.]+)=([^}]+)\}`)

// Sample is an example request for m: its REQUIRED fields set.
func (a *API) Sample(m *Method) *Value {
	msg := a.Message(m.Input)
	if msg == nil {
		return &Value{Kind: "message", Type: m.Input}
	}
	names := HTTPNames(m)
	if m.NameField != "" && names[m.NameField] == "" {
		if r := a.Resource(m.Resource); r != nil && len(r.Patterns) > 0 {
			names[m.NameField] = fillPattern(r.Patterns[0])
		}
	}
	v := &Value{Kind: "message", Type: msg.FullName}
	for _, name := range m.Required {
		f := msg.Field(name)
		if f == nil {
			continue
		}
		if s, ok := names[name]; ok && f.Type == "string" && !f.Repeated {
			v.Fields = append(v.Fields, &FieldValue{Field: f, Value: &Value{Kind: "string", Text: s}})
			continue
		}
		v.Fields = append(v.Fields, &FieldValue{Field: f, Value: a.sampleField(msg, f, 0)})
	}
	return v
}

func (a *API) sampleField(parent *Message, f *Field, depth int) *Value {
	switch {
	case f.Map:
		return &Value{Kind: "map", Items: []*Value{a.sampleScalar(parent, f, f.MapValue, depth)}}
	case f.Repeated:
		return &Value{Kind: "list", Items: []*Value{a.sampleScalar(parent, f, f.TypeName, depth)}}
	}
	return a.sampleScalar(parent, f, f.TypeName, depth)
}

// sampleScalar is one value of f (one element, when f is repeated or a map).
func (a *API) sampleScalar(parent *Message, f *Field, typeName string, depth int) *Value {
	kind := f.Type
	if f.Map {
		kind = f.MapValue
		if a.Message(kind) != nil || wellKnownKinds[kind] != "" {
			typeName, kind = kind, "message"
		} else if a.Enum(kind) != nil {
			typeName, kind = kind, "enum"
		}
	}
	switch kind {
	case "string":
		if p := a.referencedName(parent, f); p != "" {
			return &Value{Kind: "string", Text: p}
		}
		return &Value{Kind: "string", Text: exampleText(f.Name)}
	case "bytes":
		return &Value{Kind: "bytes", Text: exampleText(f.Name)}
	case "bool":
		return &Value{Kind: "bool"}
	case "int64", "uint64", "sint64", "fixed64", "sfixed64":
		return &Value{Kind: "int64"}
	case "double", "float":
		return &Value{Kind: "float"}
	case "enum":
		v := &Value{Kind: "enum", Type: typeName}
		if e := a.Enum(typeName); e != nil && len(e.Values) > 0 {
			v.Text = e.Values[0].Name
			for _, ev := range e.Values {
				if ev.Number != 0 {
					v.Text = ev.Name
					break
				}
			}
		}
		return v
	case "message":
		if k, ok := wellKnownKinds[typeName]; ok {
			v := &Value{Kind: k, Type: typeName}
			if k == "fieldmask" {
				v.Text = "display_name"
			}
			return v
		}
		v := &Value{Kind: "message", Type: typeName}
		m := a.Message(typeName)
		if m == nil || depth >= 2 {
			return v
		}
		for _, mf := range m.Fields {
			if hasBehavior(mf, "REQUIRED") && !hasBehavior(mf, "OUTPUT_ONLY") {
				v.Fields = append(v.Fields, &FieldValue{Field: mf, Value: a.sampleField(m, mf, depth+1)})
			}
		}
		return v
	}
	return &Value{Kind: "int"}
}

// referencedName is an example name for a string field that refers to a
// resource, or names its message's own resource: the pattern with its
// variables filled in. It is "" for any other field.
func (a *API) referencedName(parent *Message, f *Field) string {
	var typ string
	child := false
	switch {
	case f.Reference != nil && f.Reference.Type != "":
		typ = f.Reference.Type
	case f.Reference != nil:
		typ, child = f.Reference.ChildType, true
	case f.Name == "name" && parent != nil && parent.Resource != "":
		typ = parent.Resource
	default:
		return ""
	}
	r := a.Resource(typ)
	if typ == "*" || r == nil || len(r.Patterns) == 0 {
		return ""
	}
	p := r.Patterns[0]
	if child { // the parent of one: the pattern without its last segment pair
		segs := strings.Split(p, "/")
		if len(segs) <= 2 {
			return ""
		}
		p = strings.Join(segs[:len(segs)-2], "/")
	}
	return fillPattern(p)
}

// HTTPNames are example values of the fields m's HTTP binding captures:
// {parent=organizationalUnits/*} is "organizationalUnits/my-organizational-unit".
func HTTPNames(m *Method) map[string]string {
	out := map[string]string{}
	if m.HTTP == nil {
		return out
	}
	for _, v := range pathVariable.FindAllStringSubmatch(m.HTTP.Path, -1) {
		segs := strings.Split(v[2], "/")
		for i, s := range segs {
			switch {
			case s == "**":
				segs[i] = "my-path"
			case s == "*" && i > 0:
				segs[i] = "my-" + singularKebab(segs[i-1])
			case s == "*":
				segs[i] = "my-" + strings.ReplaceAll(v[1], "_", "-")
			}
		}
		out[v[1]] = strings.Join(segs, "/")
	}
	return out
}

// fillPattern fills a pattern's variables: "shelves/{shelf}/books/{book}" is
// "shelves/my-shelf/books/my-book".
func fillPattern(p string) string {
	segs := strings.Split(p, "/")
	for i, s := range segs {
		if strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}") {
			name := strings.Trim(s, "{}")
			if k := strings.IndexByte(name, '='); k >= 0 {
				name = name[:k]
			}
			segs[i] = "my-" + strings.ReplaceAll(name, "_", "-")
		}
	}
	return strings.Join(segs, "/")
}

// singularKebab is a collection segment as one item's name:
// "organizationalUnits" is "organizational-unit".
func singularKebab(collection string) string {
	var b strings.Builder
	for i, r := range strings.TrimSuffix(collection, "s") {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				b.WriteByte('-')
			}
			r += 'a' - 'A'
		}
		b.WriteRune(r)
	}
	return b.String()
}

// exampleText is a field name as example text: "display_name" is
// "display-name", "hold_id" is "my-hold".
func exampleText(name string) string {
	if strings.HasSuffix(name, "_id") {
		return "my-" + strings.ReplaceAll(strings.TrimSuffix(name, "_id"), "_", "-")
	}
	return strings.ReplaceAll(name, "_", "-")
}

func hasBehavior(f *Field, b string) bool {
	for _, x := range f.Behaviors {
		if x == b {
			return true
		}
	}
	return false
}
