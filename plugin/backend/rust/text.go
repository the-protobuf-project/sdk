// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rust

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var blankRuns = regexp.MustCompile(`\n{3,}`)

// tidy removes trailing blanks and the runs of blank lines template
// conditionals leave, as rustfmt does.
func tidy(b []byte) []byte {
	lines := strings.Split(string(b), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " \t")
	}
	s := blankRuns.ReplaceAllString(strings.Join(lines, "\n"), "\n\n")
	s = strings.ReplaceAll(s, "{\n\n", "{\n")
	s = regexp.MustCompile(`\n\n(\s*})`).ReplaceAllString(s, "\n$1")
	return []byte(strings.TrimRight(s, "\n") + "\n")
}

// rustString is a Rust string literal.
func rustString(s string) string { return strconv.Quote(s) }

// rustDoc renders text as doc comment lines starting with prefix ("/// ",
// "//! "), each ending in a newline.
func rustDoc(prefix, s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	var b strings.Builder
	bare := strings.TrimRight(prefix, " ")
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimRight(l, " \t")
		if l == "" {
			b.WriteString(bare + "\n")
			continue
		}
		b.WriteString(prefix + l + "\n")
	}
	return b.String()
}

// useLine is a use declaration of names from root, as rustfmt writes it:
// sorted, braces only for several. Width is left to the caller.
func useLine(root string, first string, rest []string) string {
	names := append([]string{first}, rest...)
	seen := map[string]bool{}
	var uniq []string
	for _, n := range names {
		if n != "" && !seen[n] {
			seen[n] = true
			uniq = append(uniq, n)
		}
	}
	sort.Slice(uniq, func(i, j int) bool { return rustfmtLess(uniq[i], uniq[j]) })
	switch len(uniq) {
	case 0:
		return ""
	case 1:
		return "use " + root + "::" + uniq[0] + ";"
	}
	return "use " + root + "::{" + strings.Join(uniq, ", ") + "};"
}

// rustfmtLess orders use-list names as rustfmt (style edition 2024) does:
// uppercase (types) before lowercase (modules), then by name.
func rustfmtLess(a, b string) bool {
	la, lb := a != "" && a[0] >= 'a' && a[0] <= 'z', b != "" && b[0] >= 'a' && b[0] <= 'z'
	if la != lb {
		return lb
	}
	return a < b
}

// gapicField is the field of the private Gapic struct holding a proto
// service's GAPIC client.
func gapicField(proto string) string {
	return strings.ReplaceAll(rustSnake(strings.ReplaceAll(proto, ".", "_")), "__", "_")
}
