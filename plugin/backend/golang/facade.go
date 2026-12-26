// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

// facade.go builds the views the facade templates render: the client, one
// facade type per service node, the errors, the options.

import (
	"fmt"
	"sort"
	"time"

	"github.com/the-protobuf-project/sdk/plugin/ir"
)

func (g *gen) view() (*sdkView, error) {
	if g.v != nil {
		return g.v, nil
	}
	v, err := g.buildView()
	g.v = v
	return v, err
}

func (g *gen) buildView() (*sdkView, error) {
	c := g.api.Client
	v := &sdkView{
		Pkg: g.pkg, Module: g.module, Title: g.cfg.Title, Name: g.cfg.Name, Description: g.cfg.Description,
		Endpoint:    c.Endpoint(),
		EnvEndpoint: c.EnvPrefix + "_ENDPOINT", EnvInsecure: c.EnvPrefix + "_INSECURE", EnvCAFile: c.EnvPrefix + "_CA_FILE",
		Auth: c.Auth, AuthHeader: c.AuthHeader, AuthEnv: c.AuthEnv,
		TLS: c.TLS, MaxRetries: c.MaxRetries, Metadata: c.Metadata,
		Codes: grpcCodes, GoVersion: g.goCfg.GoVersion, Repo: g.goCfg.Repository,
	}
	if c.TimeoutSeconds > 0 {
		v.Timeout = fmt.Sprintf("%d", time.Duration(c.TimeoutSeconds*float64(time.Second)))
		v.Timeout = "time.Duration(" + v.Timeout + ")"
	}
	gapicOf := map[string]*gapicPackage{}
	for _, p := range g.gapics {
		gapicOf[p.ProtoPackage] = p
	}
	byName := map[string]*svcView{}
	var build func(n *ir.Service, root, parent *svcView) (*svcView, error)
	build = func(n *ir.Service, root, parent *svcView) (*svcView, error) {
		s := &svcView{Node: n, Field: n.Name, Type: n.TypeName, Key: n.Key, Doc: n.Doc, Parent: parent}
		if root == nil {
			root = s
			s.File = "service/" + n.Key + ".go"
			s.DocFile = "docs/" + n.Key + ".md"
		}
		s.Root = root
		s.GAPIC = gapicOf[n.Package]
		s.GAPICClient = s.GAPIC.Clients[n.ProtoName]
		for _, m := range n.Methods {
			mv, err := g.methodView(s, m)
			if err != nil {
				return nil, err
			}
			s.Methods = append(s.Methods, mv)
		}
		s.Modify = g.modifyView(s)
		v.All = append(v.All, s)
		for _, ch := range n.Children {
			cv, err := build(ch, root, s)
			if err != nil {
				return nil, err
			}
			s.Children = append(s.Children, cv)
		}
		return s, nil
	}
	for _, n := range g.api.Services {
		if n.StubOnly() {
			continue // its messages and gRPC stub only, in pb/
		}
		s, err := build(n, nil, nil)
		if err != nil {
			return nil, err
		}
		v.Roots = append(v.Roots, s)
		if !n.Hidden {
			v.Visible = append(v.Visible, s)
		}
		byName[n.Name] = s
		v.Keys = append(v.Keys, n.Key)
	}
	for _, s := range v.All {
		for _, n := range s.Node.Nested {
			if ns := byName[n]; ns != nil {
				s.Nested = append(s.Nested, ns)
			}
		}
	}
	// Errors.
	seen := map[string]bool{}
	for _, d := range g.api.Errors {
		for _, r := range d.Reasons {
			if seen[r.Name] {
				continue
			}
			seen[r.Name] = true
			v.Reasons = append(v.Reasons, reasonView{
				Name: r.Name, Reason: r.Reason, Code: r.Code, GoCode: goCode(r.Code), Domain: d.Domain,
				Description: r.Description, Fix: r.Fix,
			})
		}
	}
	if !g.cfg.Errors.SentinelsEnabled() {
		v.Reasons = nil
	}
	sort.Slice(v.Reasons, func(i, j int) bool { return v.Reasons[i].Name < v.Reasons[j].Name })
	if len(v.Reasons) > 0 {
		v.Example, v.ExampleReason = v.Reasons[0].Name, v.Reasons[0].Reason
	}
	for _, s := range v.All {
		for _, m := range s.Methods {
			if m.Paged && v.ExampleList == "" {
				t, _ := g.goName(m.Params)
				v.ExampleList = fmt.Sprintf("%s.%sAutoPaging(ctx, &%s%s)", s.Access(), m.Name, t, g.literal(g.message(m.Params), m.Fill, 0, httpNames(m.M)))
				v.ExampleListDoc = fmt.Sprintf("%s.%sAutoPaging(ctx, params)", s.Access(), m.Name)
			}
		}
	}
	if v.ExampleList == "" {
		v.ExampleList = "<Service>.ListAutoPaging(ctx, params)"
		v.ExampleListDoc = v.ExampleList
	}
	if len(v.Reasons) > 0 {
		v.TestCode, v.TestDomain = v.Reasons[0].GoCode, v.Reasons[0].Domain
	}
	g.testCases(v)
	if f := v.First; f != nil {
		t, _ := g.goName(f.Params)
		var names map[string]string
		for _, s := range v.All {
			for _, m := range s.Methods {
				if s.Access() == f.Access && m.Name == f.Method {
					names = httpNames(m.M)
				}
			}
		}
		v.QuickStart = fmt.Sprintf("res, err := client.%s.%s(ctx, &%s%s)", f.Access, f.Method, t, g.literal(g.message(f.Params), f.Fill, 1, names))
		v.QuickImports = g.snippetImports(v.QuickStart)
	}
	return v, nil
}

// facade renders the root package's hand-shaped code, the option package,
// internal/request, and the tests.
func (g *gen) facade() ([]genFile, error) {
	v, err := g.view()
	if err != nil {
		return nil, err
	}
	type job struct{ tmpl, path, importPath string }
	impl := g.module + "/service"
	jobs := []job{
		{"client/doc.go.tmpl", "doc.go", g.module},
		{"client/client.go.tmpl", "service/client.go", impl},
		{"client/errors.go.tmpl", "service/errors.go", impl},
		{"client/pagination.go.tmpl", "service/pagination.go", impl},
		{"transport/option.go.tmpl", "option/option.go", g.module + "/option"},
		{"transport/request.go.tmpl", "internal/request/request.go", g.module + "/internal/request"},
		{"client/client_test.go.tmpl", "client_test.go", g.module + "_test"},
	}
	var out []genFile
	for _, j := range jobs {
		src, err := g.renderGo(j.tmpl, j.importPath, v)
		if err != nil {
			return nil, err
		}
		out = append(out, genFile{path: j.path, content: src})
	}
	for _, s := range v.Roots {
		src, err := g.renderGo("client/service.go.tmpl", impl, struct {
			*sdkView
			S *svcView
		}{v, s})
		if err != nil {
			return nil, err
		}
		out = append(out, genFile{path: s.File, content: src})
	}
	src, err := g.renderGo("transport/transport.go.tmpl", impl, v)
	if err != nil {
		return nil, err
	}
	out = append(out, genFile{path: "service/transport.go", content: src})
	aliases, err := g.aliases(out, impl)
	if err != nil {
		return nil, err
	}
	return append(out, aliases), nil
}
