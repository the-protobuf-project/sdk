// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

// tests.go builds the generated test suite's cases: one call per method,
// with a request that fills its required fields and the fields its HTTP
// path captures (values matching the path template), the response the fake
// servers answer with, and the REST route the call must take.

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// testCase is one method as the generated tests call it.
type testCase struct {
	Svc      *svcView
	M        *methodView
	Access   string // "shelves.books"
	Service  string // proto service
	RPC      string // proto method name
	Request  string // TypeScript object literal
	Response string // what the fakes answer
	Check    string // a property of the result the test compares ("name"), if any
	CheckVal string // its value, as a TypeScript literal
	Verb     string // HTTP method
	PathRE   string // JavaScript regular expression source of the REST path
	Missing  string // a required field to leave out
	// Required is Request without Missing.
	WithoutMissing string
}

func (g *gen) testsView(v *sdkView) {
	perGapic := map[string]bool{}
	for _, s := range v.All {
		for _, m := range s.Methods {
			tc := g.testCase(s, m)
			v.Tests = append(v.Tests, tc)
			if !perGapic[s.GapicClass] && tc.Verb != "" {
				perGapic[s.GapicClass] = true
				v.PerGapic = append(v.PerGapic, tc)
			}
			if v.First == nil && m.Result != "" && !m.Paged && tc.Verb != "" {
				v.First = tc
			}
			if v.Paged == nil && m.Paged && tc.Verb != "" {
				v.Paged = tc
			}
			if v.Required == nil && tc.Missing != "" {
				v.Required = tc
			}
		}
	}
	if v.First == nil && len(v.Tests) > 0 {
		v.First = v.Tests[0]
	}
	if v.Paged != nil {
		v.PageItem = "{}"
		p := v.Paged.M.M.Pagination
		if !p.ItemIsMessage {
			v.PageItem = "'x'"
			if v.Paged.M.Item == "number" {
				v.PageItem = "1"
			}
		} else if md := g.types.message(p.ItemType); md != nil {
			if fd := md.Fields().ByName("name"); fd != nil && fd.Kind() == protoreflect.StringKind && !fd.IsList() {
				v.PageItem = "{name: 'item'}"
			}
		}
	}
}

func (g *gen) testCase(s *svcView, m *methodView) *testCase {
	tc := &testCase{Svc: s, M: m, Access: s.Access, Service: s.Node.Proto, RPC: m.M.RPC}
	in := g.types.message(m.M.Input)
	// Values for the fields the path captures, from the template.
	pathVals := map[string]string{}
	if h := m.M.HTTP; h != nil {
		tc.Verb = h.Method
		tc.PathRE, pathVals = pathRegexp(h.Path)
	}
	fill := map[string]bool{}
	for _, r := range m.M.Required {
		fill[r] = true
	}
	for p := range pathVals {
		fill[p] = true
	}
	tc.Request = g.literal(in, fill, pathVals, "", 0)
	if len(m.M.Required) > 0 {
		// Leave out a required field the path does not need, else the first.
		miss := m.M.Required[0]
		for _, r := range m.M.Required {
			if _, ok := pathVals[r]; !ok {
				miss = r
				break
			}
		}
		tc.Missing = jsName(miss)
		without := map[string]bool{}
		for k := range fill {
			if k != miss && !strings.HasPrefix(k, miss+".") {
				without[k] = true
			}
		}
		tc.WithoutMissing = g.literal(in, without, pathVals, "", 0)
	}
	out := g.types.message(m.M.OutputType)
	switch {
	case m.Paged:
		tc.Response = "{}"
	case m.Result != "" && out != nil:
		if fd := out.Fields().ByName("name"); fd != nil && fd.Kind() == protoreflect.StringKind && !fd.IsList() {
			tc.Response, tc.Check, tc.CheckVal = "{ name: 'answer/1' }", "name", "'answer/1'"
		} else {
			tc.Response = "{}"
		}
	default:
		tc.Response = "{}"
	}
	return tc
}

var tmplVar = regexp.MustCompile(`\{([\w.]+)(?:=([^}]*))?\}`)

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
