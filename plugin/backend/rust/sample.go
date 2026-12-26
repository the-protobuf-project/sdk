// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rust

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/ir"
)

// sample is a Rust expression for f's setter that the check before the
// call accepts: what the generated tests, examples and docs fill REQUIRED
// fields with.
func (g *gen) sample(f *ir.Field, m *ir.Method) string {
	one := func() string {
		switch f.Type {
		case "string":
			if f.Reference != nil {
				typ := f.Reference.Type
				if typ == "" {
					typ = f.Reference.ChildType
				}
				if res := g.api.Resource(typ); res != nil && len(res.Patterns) > 0 {
					pat := res.Patterns[0]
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
				if res := g.api.Resource(m.Resource); res != nil && len(res.Patterns) > 0 {
					return strconv.Quote(fillPattern(res.Patterns[0]))
				}
			}
			return strconv.Quote("x")
		case "bytes":
			return `b"x".to_vec()`
		case "bool":
			return "true"
		case "double", "float":
			return "1.0"
		case "enum":
			if e := g.api.Enum(f.TypeName); e != nil {
				for _, val := range e.Values {
					if val.Number != 0 {
						return fmt.Sprintf("%s::from(%d)", rustEnumName(e), val.Number)
					}
				}
			}
			return "1"
		case "message":
			if mm := g.api.Message(f.TypeName); mm != nil {
				return rustTypeName(mm) + "::new()"
			}
			if strings.HasPrefix(f.TypeName, "google.protobuf.") {
				return "wkt::" + rustPascal(strings.TrimPrefix(f.TypeName, "google.protobuf.")) + "::default()"
			}
			if pkg := g.pkgOf[f.TypeName]; googleCrateOf(pkg) != nil {
				return googleCrateOf(pkg).Lib + "::model::" + modelPath(strings.TrimPrefix(f.TypeName, pkg+".")) + "::default()"
			}
			return "Default::default()"
		}
		return "1"
	}
	switch {
	case f.Map:
		return "std::collections::HashMap::<String, String>::new()"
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
