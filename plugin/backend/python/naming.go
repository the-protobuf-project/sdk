// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package python

// naming.go holds the names GAPIC Python gives things, so that the facade
// can be generated without running GAPIC (the golden tests) and checked
// against GAPIC's output when it runs: module paths of proto packages,
// snake_case method and module names, and the trailing underscore of field
// names that are Python keywords or builtins.

import (
	"regexp"
	"strings"
	"unicode"
)

// gapicSnake is gapic-generator-python's utils.to_snake_case: method names
// ("QueryFreeBusy" gives "query_free_busy") and service module names.
func gapicSnake(s string) string {
	rs := []rune(s)
	// (?<=[a-z])([A-Z]) -> _\1
	var a []rune
	for i, r := range rs {
		if i > 0 && unicode.IsUpper(r) && isLowerASCII(rs[i-1]) {
			a = append(a, '_')
		}
		a = append(a, r)
	}
	// (?<=[^_])([A-Z])(?=[a-z]) -> _\1
	var b []rune
	for i, r := range a {
		if i > 0 && unicode.IsUpper(r) && a[i-1] != '_' && i+1 < len(a) && isLowerASCII(a[i+1]) {
			b = append(b, '_')
		}
		b = append(b, r)
	}
	// (?<=[a-z])(\d)(?=[A-Z]{2}) and (?<=[a-z])(\d)(?=[A-Z]$) -> _\1
	var c []rune
	for i, r := range b {
		if i > 0 && unicode.IsDigit(r) && isLowerASCII(b[i-1]) {
			two := i+2 < len(b) && unicode.IsUpper(b[i+1]) && unicode.IsUpper(b[i+2])
			last := i+2 == len(b) && unicode.IsUpper(b[i+1])
			if two || last {
				c = append(c, '_')
			}
		}
		c = append(c, r)
	}
	return strings.ToLower(string(c))
}

func isLowerASCII(r rune) bool { return r >= 'a' && r <= 'z' }

// gapicVersionRE is the version segment GAPIC recognizes in a package.
var gapicVersionRE = regexp.MustCompile(`^v[0-9]+(p[0-9]+)?((alpha|beta)[0-9]*)?$`)

// gapicModule is the dotted Python path GAPIC generates a proto package
// into, with its default naming: "acme.shop.v1" gives "acme.shop_v1",
// "protobuf.rfc9073.resource.v1" gives "protobuf.rfc9073.resource_v1".
func gapicModule(pkg string) string {
	parts := strings.Split(pkg, ".")
	for i := range parts {
		parts[i] = strings.ReplaceAll(strings.ToLower(parts[i]), "-", "_")
	}
	if n := len(parts); n > 1 && gapicVersionRE.MatchString(parts[n-1]) {
		return strings.Join(append(parts[:n-2:n-2], parts[n-2]+"_"+parts[n-1]), ".")
	}
	return strings.Join(parts, ".")
}

// reservedNames is gapic-generator-python's utils.RESERVED_NAMES: a field
// with one of these names is name_ in proto-plus.
var reservedNames = map[string]bool{}

func init() {
	for _, n := range strings.Fields(`any format yield await False return continue as pass next
		class list breakpoint import mapping zip locals max and finally dir def elif from
		nonlocal min not object global with else __peg_parser__ del range open assert all
		except while license raise True lambda for or if in async slice is break hash None
		try type exec help ignore_unknown_fields self cls`) {
		reservedNames[n] = true
	}
}

// fieldAttr is a proto field's attribute name on a proto-plus message.
func fieldAttr(proto string) string {
	if reservedNames[proto] {
		return proto + "_"
	}
	return proto
}

// pyKeywords are Python's keywords and soft keywords that cannot be
// identifiers of the facade.
var pyKeywords = map[string]bool{}

func init() {
	for _, n := range strings.Fields(`False None True and as assert async await break class
		continue def del elif else except finally for from global if import in is lambda
		nonlocal not or pass raise return try while with yield`) {
		pyKeywords[n] = true
	}
}

// ident makes s a usable Python identifier by appending _ to a keyword.
func ident(s string) string {
	if pyKeywords[s] {
		return s + "_"
	}
	return s
}
