// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rust

import (
	"sort"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/ir"
)

// viewTypes fills v.Types and v.TypeGroups from the API's top-level messages
// and enums.
func (g *gen) viewTypes(v *view, pkgs map[string]*pkgView) {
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
}

// viewServices builds the service tree into v and fills v.Roots, v.Visible,
// v.All, the samples and v.ReadmeTypes.
func (g *gen) viewServices(v *view, pkgs map[string]*pkgView) error {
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
			return err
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
	return nil
}
