// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package python

import (
	"strconv"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/ir"
)

// sample is a Python literal for f that a fake server accepts: what the
// generated tests and docs fill REQUIRED fields with.
func (g *gen) sample(f *ir.Field, m *ir.Method) string {
	one := func() string {
		switch f.Type {
		case "string":
			if f.Reference != nil {
				typ := f.Reference.Type
				if typ == "" {
					typ = f.Reference.ChildType
				}
				if r := g.api.Resource(typ); r != nil && len(r.Patterns) > 0 {
					pat := r.Patterns[0]
					if f.Reference.ChildType != "" {
						if i := strings.LastIndex(pat, "/"); i > 0 {
							if j := strings.LastIndex(pat[:i], "/"); j > 0 {
								pat = pat[:j]
							} else {
								pat = ""
							}
						}
					}
					if pat != "" {
						return strconv.Quote(fillPattern(pat))
					}
				}
			}
			if s, ok := ir.HTTPNames(m)[f.Name]; ok {
				return strconv.Quote(s)
			}
			if f.Name == m.NameField || f.Name == "name" {
				if r := g.api.Resource(m.Resource); r != nil && len(r.Patterns) > 0 {
					return strconv.Quote(fillPattern(r.Patterns[0]))
				}
			}
			return strconv.Quote("x")
		case "bytes":
			return `b"x"`
		case "bool":
			return "True"
		case "double", "float":
			return "1.0"
		case "enum":
			if e := g.api.Enum(f.TypeName); e != nil {
				for _, val := range e.Values {
					if val.Number != 0 {
						return pyEnumName(e) + "." + val.Name
					}
				}
				return pyEnumName(e) + "(0)"
			}
			return "1"
		case "message":
			if mm := g.api.Message(f.TypeName); mm != nil {
				return pyTypeName(mm) + "()"
			}
			switch f.TypeName {
			case "google.protobuf.Timestamp":
				return "datetime.datetime(2026, 1, 1, tzinfo=datetime.timezone.utc)"
			case "google.protobuf.Duration":
				return "datetime.timedelta(seconds=1)"
			}
			if h, ok := wkt[f.TypeName]; ok {
				switch h {
				case "bool":
					return "True"
				case "str":
					return `"x"`
				case "bytes":
					return `b"x"`
				case "float":
					return "1.0"
				case "int":
					return "1"
				}
				return "{}"
			}
			if n, err := g.pb2Name(f.TypeName); err == nil {
				return n + "()"
			}
			return "None"
		}
		return "1"
	}
	switch {
	case f.Map:
		return "{}"
	case f.Repeated:
		return "[" + one() + "]"
	}
	return one()
}

// fillPattern turns "shelves/{shelf}/books/{book}" into
// "shelves/shelf-1/books/book-1".
func fillPattern(p string) string {
	var b strings.Builder
	for {
		i := strings.IndexByte(p, '{')
		if i < 0 {
			b.WriteString(p)
			return b.String()
		}
		j := strings.IndexByte(p[i:], '}')
		if j < 0 {
			b.WriteString(p)
			return b.String()
		}
		b.WriteString(p[:i])
		name := p[i+1 : i+j]
		if k := strings.IndexByte(name, '='); k >= 0 {
			name = name[:k]
		}
		b.WriteString(strings.ReplaceAll(name, "_", "-") + "-1")
		p = p[i+j+1:]
	}
}

// firstSentence is a comment's first sentence, on one line.
func firstSentence(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "\n\n"); i >= 0 {
		s = s[:i]
	}
	s = strings.Join(strings.Fields(s), " ")
	if i := strings.Index(s, ". "); i >= 0 {
		s = s[:i+1]
	}
	return s
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}
