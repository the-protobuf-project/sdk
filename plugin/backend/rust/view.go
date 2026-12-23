// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rust

// view.go builds what the templates see from the IR: the client, its
// service tree with Rust names, each method's request and result types, the
// re-exported types, and the error reasons. Names of what librarian
// generates follow its rules (librarian's internal/sidekick/rust/codec.go).

import (
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/config"
	"github.com/the-protobuf-project/sdk/plugin/ir"
)

func (g *gen) view() (*view, error) {
	r, c := g.rCfg, g.api.Client
	v := &view{
		Name: g.cfg.Name, Title: g.cfg.Title, Description: strings.TrimSpace(g.cfg.Description),
		Crate: r.Crate, Lib: r.Lib(), Repository: r.Repository, Client: r.Client,
		Version: g.in.Version, RustVersion: r.RustVersion,
		Endpoint: c.Endpoint(), TLS: c.TLS, EnvPrefix: c.EnvPrefix,
		EnvEndpoint: c.EnvPrefix + "_ENDPOINT", EnvInsecure: c.EnvPrefix + "_INSECURE",
		Auth: c.Auth, AuthHeader: c.AuthHeader, AuthEnv: c.AuthEnv,
		MaxRetries: c.MaxRetries, TimeoutMillis: int64(c.TimeoutSeconds * 1000), Codes: grpcCodes,
	}
	switch c.Auth {
	case config.AuthAPIKey:
		v.AuthMethod = "with_api_key"
	case config.AuthBearer:
		v.AuthMethod = "with_token"
	}
	for k, val := range c.Metadata {
		v.Metadata = append(v.Metadata, [2]string{strings.ToLower(k), val})
	}
	sort.Slice(v.Metadata, func(i, j int) bool { return v.Metadata[i][0] < v.Metadata[j][0] })

	// Packages: every proto package whose types are part of the API or
	// that declares a selected service.
	pkgs := map[string]*pkgView{}
	addFile := func(pkg, file string) {
		p := pkgs[pkg]
		if p == nil {
			crate := r.Crate + "-gapic-" + strings.ReplaceAll(strings.ReplaceAll(pkg, ".", "-"), "_", "-")
			p = &pkgView{Proto: pkg, Crate: crate, Lib: strings.ReplaceAll(crate, "-", "_"), Dir: "gapic/" + crate}
			pkgs[pkg] = p
			v.Packages = append(v.Packages, p)
		}
		if !contains(p.Files, file) {
			p.Files = append(p.Files, file)
		}
	}
	for _, f := range g.api.Files {
		addFile(f.Package, f.Path)
	}
	for _, s := range g.api.Services {
		addFile(s.Package, s.File)
		p := pkgs[s.Package]
		p.Services = append(p.Services, s.Proto)
		if p.DefaultHost == "" {
			p.DefaultHost = s.DefaultHost
		}
	}
	for _, p := range v.Packages {
		sort.Strings(p.Files)
		p.APIPath = path.Dir(p.Files[0])
		for _, f := range p.Files {
			if path.Dir(f) != p.APIPath {
				return nil, fmt.Errorf("sdk: rust: proto package %s spans the directories %s and %s; librarian generates one directory per crate", p.Proto, p.APIPath, path.Dir(f))
			}
		}
		if p.DefaultHost == "" {
			p.DefaultHost = c.Host
		}
	}
	sort.Slice(v.Packages, func(i, j int) bool { return v.Packages[i].Proto < v.Packages[j].Proto })
	for _, p := range v.Packages {
		for _, o := range v.Packages {
			if o != p && o.APIPath == p.APIPath {
				return nil, fmt.Errorf("sdk: rust: proto packages %s and %s share the directory %s; librarian generates one directory per crate", p.Proto, o.Proto, p.APIPath)
			}
		}
	}

	// The Google packages the API's messages use, by their crates.
	g.pkgOf = map[string]string{}
	for _, f := range g.in.Request.GetProtoFile() {
		g.indexPackage(f.GetPackage(), f.GetPackage(), f.GetMessageType(), f.GetEnumType())
	}
	usedGoogle := map[string]bool{}
	for _, m := range g.api.Messages {
		for _, f := range m.Fields {
			for _, t := range []string{f.TypeName, f.MapValue} {
				if c := googleCrateOf(g.pkgOf[t]); c != nil && !usedGoogle[c.Crate] {
					usedGoogle[c.Crate] = true
					v.GoogleCrates = append(v.GoogleCrates, c)
				}
			}
		}
	}
	sort.Slice(v.GoogleCrates, func(i, j int) bool { return v.GoogleCrates[i].Crate < v.GoogleCrates[j].Crate })
	g.v = v

	// Types.
	nested := map[string]bool{}
	for _, m := range g.api.Messages {
		if len(m.Path) > 0 {
			nested[m.Package+"."+m.Path[0]] = true
		}
	}
	for _, e := range g.api.Enums {
		if len(e.Path) > 0 {
			nested[e.Package+"."+e.Path[0]] = true
		}
	}
	for _, m := range g.api.Messages {
		if len(m.Path) > 0 || m.MapEntry {
			continue
		}
		t := &typeView{Name: m.Name, Class: rustPascal(m.ProtoName), Lib: pkgs[m.Package].Lib,
			Doc: firstSentence(m.Doc), Proto: m.FullName}
		if nested[m.FullName] {
			t.Module = rustSnake(m.ProtoName)
			t.SDKModule = rustSnake(m.Name)
		}
		v.Types = append(v.Types, t)
	}
	for _, e := range g.api.Enums {
		if len(e.Path) > 0 {
			continue
		}
		v.Types = append(v.Types, &typeView{Name: e.Name, Class: rustPascal(e.ProtoName), Lib: pkgs[e.Package].Lib,
			Enum: true, Doc: firstSentence(e.Doc), Proto: e.FullName})
	}
	sort.Slice(v.Types, func(i, j int) bool { return v.Types[i].Name < v.Types[j].Name })
	groups := map[string]*typeGroup{}
	for _, t := range v.Types {
		tg := groups[t.Lib]
		if tg == nil {
			tg = &typeGroup{Lib: t.Lib}
			groups[t.Lib] = tg
			v.TypeGroups = append(v.TypeGroups, tg)
		}
		tg.Types = append(tg.Types, t)
	}
	sort.Slice(v.TypeGroups, func(i, j int) bool { return v.TypeGroups[i].Lib < v.TypeGroups[j].Lib })

	// Services.
	var build func(s *ir.Service, root *svcView, access string) (*svcView, error)
	build = func(s *ir.Service, root *svcView, access string) (*svcView, error) {
		sv := &svcView{Node: s, Field: fieldName(s.Name), Type: s.TypeName, Key: s.Key,
			Doc: strings.TrimSpace(s.Doc), Pkg: pkgs[s.Package], GAPIC: rustPascal(s.ProtoName)}
		sv.Access = access + "." + sv.Field + "()"
		if root == nil {
			root = sv
			sv.DocFile = "docs/" + ir.Snake(s.Name) + ".md"
		}
		sv.Root = root
		root.Tree = append(root.Tree, sv)
		sv.Module = ident(ir.Snake(root.Node.Name))
		for _, m := range s.Methods {
			mv, err := g.methodView(sv, m)
			if err != nil {
				return nil, err
			}
			sv.Methods = append(sv.Methods, mv)
		}
		v.All = append(v.All, sv)
		for _, ch := range s.Children {
			cv, err := build(ch, root, sv.Access)
			if err != nil {
				return nil, err
			}
			sv.Children = append(sv.Children, cv)
		}
		return sv, nil
	}
	for _, s := range g.api.Services {
		if s.StubOnly() {
			continue // its types and GAPIC stub only
		}
		sv, err := build(s, nil, "client")
		if err != nil {
			return nil, err
		}
		v.Roots = append(v.Roots, sv)
		if !s.Hidden {
			v.Visible = append(v.Visible, sv)
		}
	}
	byName := map[string]*svcView{}
	for _, r := range v.Roots {
		byName[r.Node.Name] = r
	}
	for _, sv := range v.All {
		for _, n := range sv.Node.Nested {
			if nv := byName[n]; nv != nil {
				sv.Nested = append(sv.Nested, nv)
			}
		}
	}
	for _, sv := range v.All {
		for _, m := range sv.Methods {
			if v.SampleList == nil && m.Paged {
				v.SampleList = m
			}
			if v.Sample == nil && !m.Empty {
				v.Sample = m
			}
			if v.RequiredSample == nil && len(m.Required) > 0 {
				v.RequiredSample = m
			}
		}
	}
	var samples []string
	for _, m := range []*methodView{v.Sample, v.SampleList} {
		if m != nil {
			samples = append(samples, m.Sample)
		}
	}
	v.ReadmeTypes = v.uses(samples...)

	// Errors.
	domains := map[string]bool{}
	for _, d := range g.cfg.Errors.Domains {
		domains[d] = true
	}
	seen := map[string]bool{}
	variants := map[string]string{}
	for _, d := range g.api.Errors {
		if len(domains) > 0 && !domains[d.Domain] {
			continue
		}
		for _, rs := range d.Reasons {
			k := d.Domain + "/" + rs.Reason
			if seen[k] {
				continue
			}
			seen[k] = true
			rv := &reasonView{Variant: rs.Name, Reason: rs.Reason, Domain: d.Domain, Code: codeVariant(rs.Code),
				Description: strings.TrimSpace(rs.Description), Fix: strings.TrimSpace(rs.Fix)}
			if other, ok := variants[rv.Variant]; ok && other != rv.Reason {
				return nil, fmt.Errorf("sdk: rust: error reasons %s and %s both become ErrorReason::%s; rename one:\n    errors:\n      rename:\n        %s: <Name>", other, rv.Reason, rv.Variant, rv.Reason)
			}
			variants[rv.Variant] = rv.Reason
			v.Reasons = append(v.Reasons, rv)
		}
	}
	return v, nil
}

// librarian's naming (internal/sidekick/rust/codec.go: toSnake, toPascal,
// escapeKeyword), so the facade names what librarian generates.
