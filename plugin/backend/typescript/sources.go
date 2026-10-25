// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

import "sort"

// sources.go renders the package's TypeScript: src/, test/, examples/.

// resourceFile is what src/resources/<key>.ts renders: a service tree.
type resourceFile struct {
	*sdkView
	S *svcView
	// Nodes are the tree's nodes, root first.
	Nodes []*svcView
	// Types are the API types its signatures name; Nested the classes of
	// other files it constructs.
	Types   []string
	Nested  []*svcView
	Paged   bool
	Partial bool
}

func resourceData(v *sdkView, r *svcView) *resourceFile {
	f := &resourceFile{sdkView: v, S: r}
	types := map[string]bool{}
	nested := map[string]*svcView{}
	var walk func(*svcView)
	walk = func(s *svcView) {
		f.Nodes = append(f.Nodes, s)
		for _, m := range s.Methods {
			types[m.Params] = true
			f.Partial = true
			if m.Result != "" {
				types[m.Result] = true
			}
			if m.Paged {
				f.Paged = true
				types[m.Item] = true
			}
		}
		for _, n := range s.Nested {
			if n.File != r.File {
				nested[n.Class] = n
			}
		}
		for _, c := range s.Children {
			walk(c)
		}
	}
	walk(r)
	for t := range types {
		if t != "" && !isBuiltinType(t) {
			f.Types = append(f.Types, t)
		}
	}
	sort.Strings(f.Types)
	for _, k := range sortedKeys(nested) {
		f.Nested = append(f.Nested, nested[k])
	}
	return f
}

func isBuiltinType(t string) bool {
	switch t {
	case "string", "number", "boolean", "Uint8Array", "unknown":
		return true
	}
	return false
}

// sources renders src/ and test/.
func (g *gen) sources() ([]genFile, error) {
	v, err := g.view()
	if err != nil {
		return nil, err
	}
	var out []genFile
	static := []struct{ tmpl, path string }{
		{"src/index.ts.tmpl", "src/index.ts"},
		{"src/client.ts.tmpl", "src/client.ts"},
		{"src/types.ts.tmpl", "src/types.ts"},
		{"src/errors.ts.tmpl", "src/errors.ts"},
		{"src/version.ts.tmpl", "src/version.ts"},
		{"src/core/options.ts.tmpl", "src/core/options.ts"},
		{"src/core/transport.ts.tmpl", "src/core/transport.ts"},
		{"src/core/pagination.ts.tmpl", "src/core/pagination.ts"},
		{"src/core/message.ts.tmpl", "src/core/message.ts"},
		{"src/core/runtime.ts.tmpl", "src/core/runtime.ts"},
		{"src/internal/gax/browser.ts.tmpl", "src/internal/gax/browser.ts"},
		{"src/internal/gax/globals.ts.tmpl", "src/internal/gax/globals.ts"},
		{"test/fake.ts.tmpl", "test/fake.ts"},
		{"test/client.test.ts.tmpl", "test/client.test.ts"},
		{"test/browser.test.ts.tmpl", "test/browser.test.ts"},
	}
	for _, s := range static {
		b, err := g.render(s.tmpl, v)
		if err != nil {
			return nil, err
		}
		out = append(out, genFile{path: s.path, content: b})
	}
	for _, r := range v.Roots {
		b, err := g.render("src/resource.ts.tmpl", resourceData(v, r))
		if err != nil {
			return nil, err
		}
		out = append(out, genFile{path: "src/" + r.File + ".ts", content: b})
	}
	return out, nil
}
