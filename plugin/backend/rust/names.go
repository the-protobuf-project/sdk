// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rust

import (
	"strings"
	"unicode"

	"github.com/iancoleman/strcase"
	"github.com/the-protobuf-project/sdk/plugin/ir"
)

// codeVariant is the Code variant of a status code name.
func codeVariant(code string) string {
	for _, c := range grpcCodes {
		if c.Code == code {
			return c.Variant
		}
	}
	return "Unknown"
}

// rustTypeName is an API message's or enum's path from the crate root:
// "Book", or "book::State" for a nested one.
func rustTypeName(m *ir.Message) string {
	if len(m.Path) == 0 {
		return m.Name
	}
	parts := []string{rustSnake(m.Name)}
	for i, p := range m.Path {
		if i < len(m.Path)-1 {
			parts = append(parts, rustSnake(p))
		} else {
			parts = append(parts, rustPascal(p))
		}
	}
	return strings.Join(parts, "::")
}

func rustEnumName(e *ir.Enum) string {
	if len(e.Path) == 0 {
		return e.Name
	}
	parts := []string{rustSnake(e.Name)}
	for i, p := range e.Path {
		if i < len(e.Path)-1 {
			parts = append(parts, rustSnake(p))
		} else {
			parts = append(parts, rustPascal(p))
		}
	}
	return strings.Join(parts, "::")
}

func scalarType(kind string) string {
	switch kind {
	case "string":
		return "String"
	case "bytes":
		return "bytes::Bytes"
	case "bool":
		return "bool"
	case "double":
		return "f64"
	case "float":
		return "f32"
	case "int32", "sint32", "sfixed32":
		return "i32"
	case "int64", "sint64", "sfixed64":
		return "i64"
	case "uint32", "fixed32":
		return "u32"
	case "uint64", "fixed64":
		return "u64"
	}
	return "i32"
}

// modelPath is a type's path in a librarian model module: "Interval", or
// "date_time::TimeOffset" for a nested one.
func modelPath(rel string) string {
	parts := strings.Split(rel, ".")
	for i := range parts[:len(parts)-1] {
		parts[i] = rustSnake(parts[i])
	}
	parts[len(parts)-1] = rustPascal(parts[len(parts)-1])
	return strings.Join(parts, "::")
}

func rustSnake(s string) string { return librarianEscape(rustSnakeNoMangling(s)) }

func rustSnakeNoMangling(s string) string {
	if strings.ToLower(s) == s {
		return s
	}
	return strcase.ToSnake(s)
}

func rustPascal(s string) string {
	if s == "" {
		return ""
	}
	if strings.ToUpper(s) == s {
		return librarianEscape(strcase.ToCamel(s))
	}
	if unicode.IsUpper([]rune(s)[0]) && !strings.ContainsRune(s, '_') {
		return librarianEscape(s)
	}
	return librarianEscape(strcase.ToCamel(s))
}

func librarianEscape(s string) string {
	switch s {
	case "_", "crate", "self", "super", "Self":
		return s + "_"
	}
	if s != "" && unicode.IsNumber([]rune(s)[0]) {
		return "_" + s
	}
	if keywords[s] {
		return "r#" + s
	}
	return s
}
