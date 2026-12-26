// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package ir

// roles.go finds the roles of a method's request fields and the resources a
// method name or a request reference names.

import (
	"sort"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
)

// fieldRoles sets the request fields that play a role: required ones, name,
// parent, the resource, its id, the update mask and the etag.
func (b *builder) fieldRoles(m *Method, in *irv1.Message) {
	if in == nil {
		return
	}
	for _, f := range in.Fields {
		for _, bh := range f.Behavior {
			if bh == "required" {
				m.Required = append(m.Required, lastName(f.Name))
			}
		}
	}
	if isKind(fieldNamed(in, "name"), "string") {
		m.NameField = "name"
	}
	if isKind(fieldNamed(in, "parent"), "string") {
		m.ParentField = "parent"
	}
	if m.Resource != "" {
		r := b.resources[m.Resource]
		if r.Message != "" {
			for _, f := range in.Fields {
				if isKind(&f, "message") && f.TypeName == r.Message && f.Cardinality != "repeated" {
					m.ResourceField = lastName(f.Name)
					break
				}
			}
		}
		for _, sing := range []string{r.Singular, b.protoNames[m.Resource][0]} {
			if id := fieldNamed(in, Snake(sing)+"_id"); id != nil && m.Kind == KindCreate {
				m.IDField = lastName(id.Name)
			}
		}
	}
	if f := fieldNamed(in, "update_mask"); isKind(f, "message") && f.TypeName == "google.protobuf.FieldMask" {
		m.UpdateMaskField = "update_mask"
	}
	if isKind(fieldNamed(in, "etag"), "string") {
		m.EtagField = "etag"
	}
}

// isKind reports whether f is a field of that type, a map's value type not
// counting: a map is a field of its own kind.
func isKind(f *irv1.Field, typ string) bool {
	return f != nil && f.Type == typ && f.Cardinality != "map"
}

// resourceNamed finds the resource whose singular (or plural) is rest in
// PascalCase.
func (b *builder) resourceNamed(rest string, plural bool) string {
	var found []string
	for t, r := range b.resources {
		names := [][2]string{{r.Singular, r.Plural}, b.protoNames[t]}
		for _, nm := range names {
			n := nm[0]
			if plural {
				n = nm[1]
			}
			if Pascal(n) == rest {
				found = append(found, t)
				break
			}
		}
	}
	if len(found) == 0 {
		return ""
	}
	sort.Strings(found)
	// Prefer a resource backed by a message in the input.
	for _, t := range found {
		if b.resources[t].Message != "" {
			return t
		}
	}
	return found[0]
}

// referenced is the resource type that the string field's resource_reference
// names (its type, or child type for a parent), if the SDK knows it.
func (b *builder) referenced(in *irv1.Message, field string, child bool) string {
	if in == nil {
		return ""
	}
	f := fieldNamed(in, field)
	if !isKind(f, "string") || f.Reference == nil {
		return ""
	}
	t := f.Reference.Type
	if child {
		t = f.Reference.ChildType
	}
	if _, ok := b.resources[t]; !ok {
		return ""
	}
	return t
}

// stripWord removes the first of words found in name: RotateWebhookSecret
// without Webhook is RotateSecret.
func stripWord(name string, words ...string) string {
	for _, w := range words {
		if w != "" && strings.Contains(name, w) {
			return strings.Replace(name, w, "", 1)
		}
	}
	return name
}
