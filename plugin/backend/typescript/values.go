// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// pathRegexp turns a path template into a regular expression source, and
// gives each captured field a value matching it.
func pathRegexp(tmpl string) (string, map[string]string) {
	vals := map[string]string{}
	var re strings.Builder
	re.WriteString("^")
	last := 0
	n := 0
	for _, loc := range tmplVar.FindAllStringSubmatchIndex(tmpl, -1) {
		re.WriteString(regexp.QuoteMeta(tmpl[last:loc[0]]))
		field := tmpl[loc[2]:loc[3]]
		pattern := "*"
		if loc[4] >= 0 {
			pattern = tmpl[loc[4]:loc[5]]
		}
		var val []string
		var pr []string
		for _, seg := range strings.Split(pattern, "/") {
			switch seg {
			case "*":
				n++
				val = append(val, "id"+strconv.Itoa(n))
				pr = append(pr, "[^/]+")
			case "**":
				n++
				val = append(val, "id"+strconv.Itoa(n))
				pr = append(pr, ".+")
			default:
				val = append(val, seg)
				pr = append(pr, regexp.QuoteMeta(seg))
			}
		}
		vals[field] = strings.Join(val, "/")
		re.WriteString(strings.Join(pr, "/"))
		last = loc[1]
	}
	re.WriteString(regexp.QuoteMeta(tmpl[last:]))
	re.WriteString("$")
	return re.String(), vals
}

// literal is a TypeScript object literal of message md filling the fields
// named in fill (dotted paths, relative to prefix), path-captured ones with
// their values.
func (g *gen) literal(md protoreflect.MessageDescriptor, fill map[string]bool, pathVals map[string]string, prefix string, depth int) string {
	if md == nil || depth > 4 {
		return "{}"
	}
	var parts []string
	for i := 0; i < md.Fields().Len(); i++ {
		fd := md.Fields().Get(i)
		p := prefix + string(fd.Name())
		want := fill[p]
		nested := false
		for k := range fill {
			if strings.HasPrefix(k, p+".") {
				nested = true
			}
		}
		if !want && !nested {
			continue
		}
		var val string
		switch {
		case nested && fd.Message() != nil && !fd.IsList() && !fd.IsMap():
			val = g.literal(fd.Message(), fill, pathVals, p+".", depth+1)
		case pathVals[p] != "" && fd.Kind() == protoreflect.StringKind:
			val = tsString(pathVals[p])
		default:
			val = g.sample(fd, depth)
		}
		parts = append(parts, jsName(string(fd.Name()))+": "+val)
	}
	if len(parts) == 0 {
		return "{}"
	}
	sort.Strings(parts)
	return "{ " + strings.Join(parts, ", ") + " }"
}

// sample is an example value of a field.
func (g *gen) sample(fd protoreflect.FieldDescriptor, depth int) string {
	switch {
	case fd.IsMap():
		return "{}"
	case fd.IsList():
		return "[" + g.single(fd, depth) + "]"
	}
	return g.single(fd, depth)
}

func (g *gen) single(fd protoreflect.FieldDescriptor, depth int) string {
	switch fd.Kind() {
	case protoreflect.StringKind:
		return "'x'"
	case protoreflect.BoolKind:
		return "true"
	case protoreflect.BytesKind:
		return "new Uint8Array([1])"
	case protoreflect.EnumKind:
		vals := fd.Enum().Values()
		return tsString(string(vals.Get(vals.Len() - 1).Name()))
	case protoreflect.MessageKind, protoreflect.GroupKind:
		switch fd.Message().FullName() {
		case "google.protobuf.Timestamp", "google.protobuf.Duration":
			return "{ seconds: '1', nanos: 0 }"
		}
		fill := map[string]bool{}
		for i := 0; i < fd.Message().Fields().Len(); i++ {
			f := fd.Message().Fields().Get(i)
			if hasBehavior(g, fd.Message(), f, "REQUIRED") {
				fill[string(f.Name())] = true
			}
		}
		return g.literal(fd.Message(), fill, nil, "", depth+1)
	case protoreflect.Int64Kind, protoreflect.Uint64Kind, protoreflect.Sint64Kind, protoreflect.Fixed64Kind, protoreflect.Sfixed64Kind:
		return "'1'"
	}
	return "1"
}

func hasBehavior(g *gen, md protoreflect.MessageDescriptor, fd protoreflect.FieldDescriptor, b string) bool {
	for _, m := range g.api.Messages {
		if m.FullName == string(md.FullName()) {
			if f := m.Field(string(fd.Name())); f != nil {
				return f.Has(b)
			}
		}
	}
	return false
}

// tsString is s as a single-quoted TypeScript string.
func tsString(s string) string {
	q := strconv.Quote(s)
	q = strings.ReplaceAll(q[1:len(q)-1], `\"`, `"`)
	return "'" + strings.ReplaceAll(q, "'", `\'`) + "'"
}
