// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package python

import (
	"regexp"
	"sort"
	"strings"
)

// moduleView is what a resources module's template sees.
type moduleView struct {
	*view
	Root    *svcView
	Nodes   []*svcView
	Imports []string
	Types   []string
	// What the module uses, so it imports nothing it does not.
	Sequence, Cached, Paged, Required bool
	// Nested are other services' roots its nodes nest (sdk.yaml nest).
	Nested []*svcView
}

// testView is what the tests see.
type testView struct {
	*view
	Imports, AsyncImports []string
	Types, AsyncTypes     []string
	AnyRequired           bool
	Methods               []*methodView
}

var pb2RE = regexp.MustCompile(`\b(google\.[\w.]+_pb2)\b`)

var identRE = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*`)

// imports are the import lines and root type names Python code using
// these expressions (hints, samples) needs.
func (g *gen) imports(exprs []string) (imports, types []string) {
	have := map[string]bool{}
	typeNames := map[string]bool{}
	for _, t := range g.v.Types {
		typeNames[t.Name] = true
	}
	ts := map[string]bool{}
	for _, e := range exprs {
		for _, m := range pb2RE.FindAllStringSubmatch(e, -1) {
			have["import "+m[1]] = true
		}
		if strings.Contains(e, "datetime.") {
			have["import datetime"] = true
		}
		// Root type names: identifiers not after a dot.
		for _, loc := range identRE.FindAllStringIndex(e, -1) {
			if loc[0] > 0 && e[loc[0]-1] == '.' {
				continue
			}
			if id := e[loc[0]:loc[1]]; typeNames[id] {
				ts[id] = true
			}
		}
	}
	for k := range have {
		imports = append(imports, k)
	}
	sort.Strings(imports)
	for k := range ts {
		types = append(types, k)
	}
	sort.Strings(types)
	return imports, types
}

// packageFiles renders src/<module>/ and tests/.
func (g *gen) packageFiles() ([]genFile, error) {
	t, err := g.templates()
	if err != nil {
		return nil, err
	}
	v := g.v
	base := "src/" + v.Module + "/"
	var out []genFile
	for _, f := range []struct{ tmpl, path string }{
		{"package/__init__.py.tmpl", base + "__init__.py"},
		{"package/_version.py.tmpl", base + "_version.py"},
		{"package/_base.py.tmpl", base + "_base.py"},
		{"package/_client.py.tmpl", base + "_client.py"},
		{"package/_exceptions.py.tmpl", base + "_exceptions.py"},
		{"package/pagination.py.tmpl", base + "pagination.py"},
		{"package/types.py.tmpl", base + "types.py"},
		{"package/resources_init.py.tmpl", base + "resources/__init__.py"},
	} {
		b, err := g.render(t, f.tmpl, v)
		if err != nil {
			return nil, err
		}
		out = append(out, genFile{path: f.path, content: b})
	}
	out = append(out, genFile{path: base + "py.typed", content: nil})
	for _, r := range v.Roots {
		mv := &moduleView{view: v, Root: r}
		var walk func(s *svcView)
		walk = func(s *svcView) {
			mv.Nodes = append(mv.Nodes, s)
			for _, c := range s.Children {
				walk(c)
			}
		}
		walk(r)
		var exprs []string
		for _, n := range mv.Nodes {
			for _, m := range n.Methods {
				exprs = append(exprs, m.Request, m.Item)
				if !m.Paged {
					exprs = append(exprs, m.Result)
				}
				for _, p := range m.Params {
					exprs = append(exprs, p.Hint)
				}
			}
		}
		mv.Imports, mv.Types = g.imports(exprs)
		for _, e := range exprs {
			if strings.Contains(e, "Sequence[") {
				mv.Sequence = true
			}
		}
		for _, n := range mv.Nodes {
			if len(n.Children) > 0 || len(n.Nested) > 0 {
				mv.Cached = true
			}
			for _, o := range n.Nested {
				if o.Module != r.Module && !containsSvc(mv.Nested, o) {
					mv.Nested = append(mv.Nested, o)
				}
			}
			for _, m := range n.Methods {
				mv.Paged = mv.Paged || m.Paged
				mv.Required = mv.Required || len(m.Required) > 0
			}
		}
		b, err := g.render(t, "package/resource.py.tmpl", mv)
		if err != nil {
			return nil, err
		}
		out = append(out, genFile{path: base + "resources/" + r.Module + ".py", content: b})
	}

	tv := &testView{view: v}
	var exprs, async []string
	for _, s := range v.All {
		for _, m := range s.Methods {
			tv.Methods = append(tv.Methods, m)
			tv.AnyRequired = tv.AnyRequired || len(m.Required) > 0
			exprs = append(exprs, m.Result)
			for _, p := range m.Params {
				if p.Required {
					exprs = append(exprs, p.Sample)
				}
			}
		}
	}
	if m := v.Sample; m != nil {
		exprs = append(exprs, m.Request, m.SampleArgs)
		async = append(async, m.SampleArgs)
		if len(m.Params) > 0 {
			exprs = append(exprs, m.Params[0].Sample)
		}
	}
	if m := v.SampleList; m != nil {
		exprs = append(exprs, m.Result, m.ItemSample, m.SampleArgs)
		async = append(async, m.Result, m.ItemSample, m.SampleArgs)
	}
	tv.Imports, tv.Types = g.imports(exprs)
	tv.AsyncImports, tv.AsyncTypes = g.imports(async)
	for _, f := range []struct{ tmpl, path string }{
		{"tests/conftest.py.tmpl", "tests/conftest.py"},
		{"tests/test_client.py.tmpl", "tests/test_client.py"},
		{"tests/test_async.py.tmpl", "tests/test_async.py"},
	} {
		b, err := g.render(t, f.tmpl, tv)
		if err != nil {
			return nil, err
		}
		out = append(out, genFile{path: f.path, content: b})
	}
	out = append(out, genFile{path: "tests/__init__.py", content: nil})
	return out, nil
}
