// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

import (
	"strings"
)

// goComment renders text as a // comment, every line prefixed; empty text
// renders nothing.
func goComment(prefix, text string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}
	var b strings.Builder
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimRight(l, " \t")
		if l == "" {
			b.WriteString(prefix + "//\n")
			continue
		}
		b.WriteString(prefix + "// " + l + "\n")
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

// markdownDoc is a proto comment fit for Markdown: unchanged but trimmed.
func markdownDoc(s string) string { return strings.TrimSpace(s) }

// firstSentence is a comment's first sentence (up to the first ". " or the
// first blank line), for tables.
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
