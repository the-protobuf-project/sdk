// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

import (
	"path/filepath"
	"strings"
)

// jsDoc renders text as a JSDoc comment at indentation prefix, with extra
// lines (notes, tags) after a blank line; nothing when both are empty.
func jsDoc(prefix, text string, extra ...string) string {
	text = strings.TrimSpace(strings.ReplaceAll(text, "*/", "*\\/"))
	var lines []string
	if text != "" {
		lines = strings.Split(text, "\n")
	}
	var more []string
	for _, e := range extra {
		if e = strings.TrimSpace(e); e != "" {
			more = append(more, e)
		}
	}
	if len(more) > 0 {
		if len(lines) > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, more...)
	}
	if len(lines) == 0 {
		return ""
	}
	if len(lines) == 1 {
		return prefix + "/** " + lines[0] + " */\n"
	}
	var b strings.Builder
	b.WriteString(prefix + "/**\n")
	for _, l := range lines {
		l = strings.TrimRight(l, " \t")
		if l == "" {
			b.WriteString(prefix + " *\n")
			continue
		}
		b.WriteString(prefix + " * " + l + "\n")
	}
	b.WriteString(prefix + " */\n")
	return b.String()
}

func indent(prefix, text string) string {
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		if l != "" {
			lines[i] = prefix + l
		}
	}
	return strings.Join(lines, "\n")
}

// firstSentence is a comment's first sentence, for tables.
func firstSentence(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "\n\n"); i >= 0 {
		s = s[:i]
	}
	s = strings.Join(strings.Fields(s), " ")
	if i := strings.Index(s, ". "); i >= 0 {
		s = s[:i+1]
	}
	return strings.ReplaceAll(s, "|", "\\|")
}

// relImport is the relative module specifier of target (from src/, no
// extension) as seen from the module from.
func relImport(from, target string) string {
	r, err := filepath.Rel(filepath.Dir(from), target)
	if err != nil {
		return target
	}
	r = filepath.ToSlash(r)
	if !strings.HasPrefix(r, ".") {
		r = "./" + r
	}
	return r
}
