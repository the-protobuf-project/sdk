// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

import (
	"regexp"
	"strings"

	"google.golang.org/protobuf/compiler/protogen"

	"github.com/the-protobuf-project/sdk/plugin/ir"
)

// kebab is a proto field name as example text: "display_name" is
// "display-name", "hold_id" is "my-hold".
func kebab(name string) string {
	if strings.HasSuffix(name, "_id") {
		return "my-" + strings.ReplaceAll(strings.TrimSuffix(name, "_id"), "_", "-")
	}
	return strings.ReplaceAll(name, "_", "-")
}

var pathVariable = regexp.MustCompile(`\{([a-z0-9_.]+)=([^}]+)\}`)

// httpNames are example values of the fields m's HTTP binding captures,
// from the binding's patterns: {parent=organizationalUnits/*} is
// "organizationalUnits/my-organizational-unit".
func httpNames(m *ir.Method) map[string]string {
	if m == nil || m.HTTP == nil {
		return nil
	}
	out := map[string]string{}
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

// singularKebab is a collection segment as one item's example name:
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

// examplePattern is an example name for a field referring to a resource:
// its pattern with each variable filled in ("organizationalUnits/{site}" is
// "organizationalUnits/my-site"), or "" when the field refers to none.
func (g *gen) examplePattern(f *protogen.Field) string {
	parent := f.Parent
	if parent == nil {
		return ""
	}
	im := g.api.Message(string(parent.Desc.FullName()))
	if im == nil {
		return ""
	}
	fd := im.Field(string(f.Desc.Name()))
	if fd == nil {
		return ""
	}
	var ref string
	child := false
	switch {
	case fd.Reference != nil && fd.Reference.Type != "":
		ref = fd.Reference.Type
	case fd.Reference != nil:
		ref, child = fd.Reference.ChildType, true
	case fd.Name == "name" && im.Resource != "":
		ref = im.Resource
	default:
		return ""
	}
	r := g.api.Resource(ref)
	if ref == "*" || r == nil || len(r.Patterns) == 0 {
		return ""
	}
	p := r.Patterns[0]
	if child { // a parent: the child's pattern without its last segment pair
		if segs := strings.Split(p, "/"); len(segs) > 2 {
			p = strings.Join(segs[:len(segs)-2], "/")
		}
	}
	segs := strings.Split(p, "/")
	for i, s := range segs {
		if strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}") {
			segs[i] = "my-" + strings.ReplaceAll(strings.Trim(s, "{}"), "_", "-")
		}
	}
	return strings.Join(segs, "/")
}
