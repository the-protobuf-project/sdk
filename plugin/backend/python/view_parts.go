// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package python

import (
	"fmt"
	"sort"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/ir"
)

// viewPackages fills v.Packages with every proto package whose types are part
// of the API or that declares a selected service, in file order, and returns
// them by proto package name.
func (g *gen) viewPackages(v *view) map[string]*pkgView {
	py := g.pyCfg
	pkgs := map[string]*pkgView{}
	addFile := func(pkg, file string) {
		p := pkgs[pkg]
		if p == nil {
			gm := gapicModule(pkg)
			p = &pkgView{Proto: pkg, GAPIC: gm, Import: py.Module + "._gapic." + gm,
				Dir: "src/" + py.Module + "/_gapic/" + strings.ReplaceAll(gm, ".", "/")}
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
	}
	for _, p := range v.Packages {
		sort.Strings(p.Files)
	}
	sort.Slice(v.Packages, func(i, j int) bool { return v.Packages[i].Proto < v.Packages[j].Proto })
	return pkgs
}

// viewTypes fills v.Types and v.TypeGroups from the API's top-level messages
// and enums.
func (g *gen) viewTypes(v *view) {
	for _, m := range g.api.Messages {
		if len(m.Path) > 0 || m.MapEntry {
			continue
		}
		v.Types = append(v.Types, &typeView{Name: m.Name, Class: m.ProtoName, From: "._gapic." + gapicModule(m.Package) + ".types",
			Doc: firstSentence(m.Doc), Proto: m.FullName, Rename: m.Name != m.ProtoName})
	}
	for _, e := range g.api.Enums {
		if len(e.Path) > 0 {
			continue
		}
		v.Types = append(v.Types, &typeView{Name: e.Name, Class: e.ProtoName, From: "._gapic." + gapicModule(e.Package) + ".types",
			Enum: true, Doc: firstSentence(e.Doc), Proto: e.FullName, Rename: e.Name != e.ProtoName})
	}
	sort.Slice(v.Types, func(i, j int) bool { return v.Types[i].Name < v.Types[j].Name })
	groups := map[string]*typeGroup{}
	for _, t := range v.Types {
		tg := groups[t.From]
		if tg == nil {
			tg = &typeGroup{From: t.From}
			groups[t.From] = tg
			v.TypeGroups = append(v.TypeGroups, tg)
		}
		if t.Rename {
			tg.Renamed = append(tg.Renamed, t)
		} else {
			tg.Plain = append(tg.Plain, t.Class)
		}
	}
	sort.Slice(v.TypeGroups, func(i, j int) bool { return v.TypeGroups[i].From < v.TypeGroups[j].From })
}

// viewServices builds the service tree into v and fills v.Roots, v.Visible,
// v.All, v.Sample and v.SampleList.
func (g *gen) viewServices(v *view, pkgs map[string]*pkgView) error {
	byName := map[string]*svcView{}
	var build func(s *ir.Service, root *svcView, access string) (*svcView, error)
	build = func(s *ir.Service, root *svcView, access string) (*svcView, error) {
		sv := &svcView{Node: s, Attr: attrName(s.Name), Class: s.TypeName, AsyncClass: "Async" + s.TypeName,
			Key: s.Key, Doc: strings.TrimSpace(s.Doc), Pkg: pkgs[s.Package]}
		sv.Access = access + "." + sv.Attr
		if root == nil {
			root = sv
			sv.Module = ident(ir.Snake(s.Name))
			sv.DocFile = "docs/" + ir.Snake(s.Name) + ".md"
		}
		sv.Root = root
		sv.Module = root.Module
		sv.GAPICModule = gapicSnake(s.ProtoName)
		sv.GAPICClient = s.ProtoName + "Client"
		sv.GAPICAsync = s.ProtoName + "AsyncClient"
		sv.Transport = s.ProtoName + "GrpcTransport"
		sv.AsyncTransport = s.ProtoName + "GrpcAsyncIOTransport"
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
			continue // its types and GAPIC transport only
		}
		sv, err := build(s, nil, "client")
		if err != nil {
			return err
		}
		v.Roots = append(v.Roots, sv)
		byName[s.Name] = sv
		if !s.Hidden {
			v.Visible = append(v.Visible, sv)
		}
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
			if v.Sample == nil && m.Result != "" {
				v.Sample = m
			}
		}
	}
	return nil
}

// viewErrors fills v.Domains and v.Reasons from the API's error domains, and
// fails when two reasons become the same constant.
func (g *gen) viewErrors(v *view) error {
	domains := map[string]bool{}
	for _, d := range g.cfg.Errors.Domains {
		domains[d] = true
	}
	seen := map[string]bool{}
	for _, d := range g.api.Errors {
		if len(domains) > 0 && !domains[d.Domain] {
			continue
		}
		if !contains(v.Domains, d.Domain) {
			v.Domains = append(v.Domains, d.Domain)
		}
		for _, r := range d.Reasons {
			k := d.Domain + "/" + r.Reason
			if seen[k] {
				continue
			}
			seen[k] = true
			v.Reasons = append(v.Reasons, &reasonView{Const: ir.ScreamingSnake(r.Name), Reason: r.Reason, Domain: d.Domain,
				Code: r.Code, Description: strings.TrimSpace(r.Description), Fix: strings.TrimSpace(r.Fix)})
		}
	}
	consts := map[string]string{}
	for _, r := range v.Reasons {
		if other, ok := consts[r.Const]; ok && other != r.Reason {
			return fmt.Errorf("sdk: python: error reasons %s and %s both become ErrorReason.%s; rename one:\n    errors:\n      rename:\n        %s: <Name>", other, r.Reason, r.Const, r.Reason)
		}
		consts[r.Const] = r.Reason
	}
	return nil
}
