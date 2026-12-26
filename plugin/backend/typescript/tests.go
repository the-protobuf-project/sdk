// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

// tests.go builds the generated test suite's cases: one call per method,
// with a request that fills its required fields and the fields its HTTP
// path captures (values matching the path template), the response the fake
// servers answer with, and the REST route the call must take.

import (
	"regexp"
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
