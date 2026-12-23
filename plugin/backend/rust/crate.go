// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rust

import "strings"

// crateView is what the crate's templates see.
type crateView struct {
	*view
	// GAPICClients are the GAPIC clients the client builds: one per proto
	// service.
	GAPICClients []*gapicClient
	// Root is the service of a module template.
	Root  *svcView
	Nodes []*svcView
	// What a module uses, so it imports nothing it does not.
	AnyPaged, AnyRequired bool
	Uses                  []string
}

type gapicClient struct {
	Field, Lib, Type, Proto string
}

func (g *gen) gapicClients() []*gapicClient {
	var out []*gapicClient
	seen := map[string]bool{}
	for _, s := range g.v.All {
		if seen[s.Node.Proto] {
			continue
		}
		seen[s.Node.Proto] = true
		out = append(out, &gapicClient{Field: gapicField(s.Node.Proto), Lib: s.Pkg.Lib, Type: s.GAPIC, Proto: s.Node.Proto})
	}
	return out
}

// crateFiles renders src/ and tests/.
func (g *gen) crateFiles() ([]genFile, error) {
	t, err := g.templates()
	if err != nil {
		return nil, err
	}
	cv := &crateView{view: g.v, GAPICClients: g.gapicClients()}
	var out []genFile
	for _, f := range []struct{ tmpl, path string }{
		{"crate/lib.rs.tmpl", "src/lib.rs"},
		{"crate/client.rs.tmpl", "src/client.rs"},
		{"crate/error.rs.tmpl", "src/error.rs"},
		{"crate/options.rs.tmpl", "src/options.rs"},
		{"crate/pager.rs.tmpl", "src/pager.rs"},
		{"crate/credentials.rs.tmpl", "src/credentials.rs"},
		{"tests/common.rs.tmpl", "tests/common/mod.rs"},
		{"tests/client.rs.tmpl", "tests/client.rs"},
	} {
		b, err := g.render(t, f.tmpl, cv)
		if err != nil {
			return nil, err
		}
		out = append(out, genFile{path: f.path, content: b})
	}
	for _, r := range g.v.Roots {
		mv := &crateView{view: g.v, GAPICClients: cv.GAPICClients, Root: r}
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
				exprs = append(exprs, m.Request, m.Result, m.Item)
				mv.AnyPaged = mv.AnyPaged || m.Paged
				mv.AnyRequired = mv.AnyRequired || len(m.Required) > 0
			}
		}
		mv.Uses = g.v.uses(exprs...)
		b, err := g.render(t, "crate/service.rs.tmpl", mv)
		if err != nil {
			return nil, err
		}
		out = append(out, genFile{path: "src/" + strings.TrimPrefix(r.Module, "r#") + ".rs", content: b})
	}
	return out, nil
}
