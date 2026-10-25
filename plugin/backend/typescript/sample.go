// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

import (
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/ir"
)

// sampleTS renders an example value as a TypeScript expression, the shape
// the generated interfaces take: camelCase fields, 64-bit integers as
// strings, enums by value name, well-known types through their helpers.
// depth is the indentation of the line the value starts on.
func sampleTS(v *ir.Value, depth int) string {
	switch v.Kind {
	case "string":
		return tsString(v.Text)
	case "bytes":
		return "new TextEncoder().encode(" + tsString(v.Text) + ")"
	case "bool":
		return "true"
	case "int":
		return "1"
	case "int64":
		return "'1'"
	case "float":
		return "1.5"
	case "enum":
		return tsString(v.Text)
	case "timestamp":
		return "Timestamp.fromDate(new Date())"
	case "duration":
		return "Duration.fromMillis(30 * 60_000)"
	case "fieldmask":
		return "FieldMask.of(" + tsString(ir.Camel(v.Text)) + ")"
	case "struct":
		return "Struct.fromJSON({ key: 'value' })"
	case "interval":
		return "{ startTime: Timestamp.fromDate(new Date()), endTime: Timestamp.fromDate(new Date(Date.now() + 3_600_000)) }"
	case "list":
		return "[" + sampleTS(v.Items[0], depth) + "]"
	case "map":
		return "{ key: " + sampleTS(v.Items[0], depth) + " }"
	}
	if len(v.Fields) == 0 {
		return "{}"
	}
	ind := strings.Repeat("  ", depth+1)
	var b strings.Builder
	b.WriteString("{\n")
	for _, f := range v.Fields {
		b.WriteString(ind + jsName(f.Field.Name) + ": " + sampleTS(f.Value, depth+1) + ",\n")
	}
	b.WriteString(strings.Repeat("  ", depth) + "}")
	return b.String()
}
