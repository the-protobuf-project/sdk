// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Example names and text for sample values: path variables and patterns.

package ir

import (
	"regexp"
	"strings"
)

var pathVariable = regexp.MustCompile(`\{([a-z0-9_.]+)=([^}]+)\}`)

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
