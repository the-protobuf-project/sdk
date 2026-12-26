// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package python

import (
	"regexp"
	"strconv"
	"strings"
)

var blankRuns = regexp.MustCompile(`\n{4,}`)

// tidyPython removes trailing blanks and collapses runs of blank lines
// left by template conditionals to two (PEP 8's maximum).
func tidyPython(b []byte) []byte {
	lines := strings.Split(string(b), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " \t")
	}
	s := blankRuns.ReplaceAllString(strings.Join(lines, "\n"), "\n\n\n")
	return []byte(strings.TrimRight(s, "\n") + "\n")
}

// pycall lays out a call (or def) as ruff format (black style, line length
// 88) does: on one line when it fits; else its arguments on one indented
// line; else one argument per line, with a trailing comma. indent is the
// column it starts at; head is what precedes the parenthesis
// ("result = client.shelves.create"), tail what follows it (":").
func pycall(indent int, head string, args []string, tail string) string {
	const width = 88
	pad := strings.Repeat(" ", indent)
	one := head + "(" + strings.Join(args, ", ") + ")" + tail
	if indent+len(one) <= width || len(args) == 0 {
		return one
	}
	inner := pad + "    " + strings.Join(args, ", ")
	if len(inner) <= width && !strings.Contains(strings.Join(args, ""), "*") {
		return head + "(\n" + inner + "\n" + pad + ")" + tail
	}
	var b strings.Builder
	b.WriteString(head + "(\n")
	for _, a := range args {
		b.WriteString(pad + "    " + a + ",\n")
	}
	b.WriteString(pad + ")" + tail)
	return b.String()
}

// pyString is a Python string literal.
func pyString(s string) string { return strconv.Quote(s) }

// pyDoc is text fit for the inside of a """docstring""", indented by
// prefix on every line but the first.
func pyDoc(prefix, s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"""`, `\"\"\"`)
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t")
		if i > 0 && lines[i] != "" {
			lines[i] = prefix + lines[i]
		}
	}
	return strings.Join(lines, "\n")
}

// pyComment renders text as # comments with prefix.
func pyComment(prefix, s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	var b strings.Builder
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimRight(l, " \t")
		if l == "" {
			b.WriteString(prefix + "#\n")
			continue
		}
		b.WriteString(prefix + "# " + l + "\n")
	}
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
