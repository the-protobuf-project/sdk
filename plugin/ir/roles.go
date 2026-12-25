// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package ir

// roles.go finds the roles of a method's request fields and the resources a
// method name or a request reference names.

import (
	"sort"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
)

// fieldRoles sets the request fields that play a role: required ones, name,
// parent, the resource, its id, the update mask and the etag.
func (b *builder) fieldRoles(m *Method, md protoreflect.MethodDescriptor) {
	in := md.Input()
	for i := 0; i < in.Fields().Len(); i++ {
		f := in.Fields().Get(i)
		for _, bh := range fieldBehaviors(f) {
			if bh == "REQUIRED" {
				m.Required = append(m.Required, string(f.Name()))
			}
		}
	}
	if f := in.Fields().ByName("name"); f != nil && f.Kind() == protoreflect.StringKind {
		m.NameField = "name"
	}
	if f := in.Fields().ByName("parent"); f != nil && f.Kind() == protoreflect.StringKind {
		m.ParentField = "parent"
	}
	if m.Resource != "" {
		r := b.resources[m.Resource]
		if r.Message != "" {
			for i := 0; i < in.Fields().Len(); i++ {
				f := in.Fields().Get(i)
				if f.Message() != nil && string(f.Message().FullName()) == r.Message && !f.IsList() {
					m.ResourceField = string(f.Name())
					break
				}
			}
		}
		for _, sing := range []string{r.Singular, b.protoNames[m.Resource][0]} {
			if id := in.Fields().ByName(protoreflect.Name(Snake(sing) + "_id")); id != nil && m.Kind == KindCreate {
				m.IDField = string(id.Name())
			}
		}
	}
	if f := in.Fields().ByName("update_mask"); f != nil && f.Message() != nil && f.Message().FullName() == "google.protobuf.FieldMask" {
		m.UpdateMaskField = "update_mask"
	}
	if f := in.Fields().ByName("etag"); f != nil && f.Kind() == protoreflect.StringKind {
		m.EtagField = "etag"
	}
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
	if f == nil || f.Type != "string" || f.Reference == nil {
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
