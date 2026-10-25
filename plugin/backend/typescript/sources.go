// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

// sources.go renders the package's TypeScript: src/, test/, examples/.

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
		b, err := g.render("src/resource.ts.tmpl", struct {
			*sdkView
			S *svcView
		}{v, r})
		if err != nil {
			return nil, err
		}
		out = append(out, genFile{path: "src/" + r.File + ".ts", content: b})
	}
	return out, nil
}
