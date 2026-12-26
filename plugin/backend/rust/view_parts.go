// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rust

import (
	"fmt"
	"path"
	"sort"
	"strings"
)

// viewPackages fills v.Packages and returns them by proto package name. It
// fails when a package spans directories or two packages share one.
func (g *gen) viewPackages(v *view) (map[string]*pkgView, error) {
	r, c := g.rCfg, g.api.Client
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
	return pkgs, nil
}

// viewGoogleCrates indexes the packages of the request into g.pkgOf, fills
// v.GoogleCrates and sets g.v.
func (g *gen) viewGoogleCrates(v *view) {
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
}

// viewErrors fills v.Reasons from the API's error domains, and fails when two
// reasons become the same variant.
func (g *gen) viewErrors(v *view) error {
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
				return fmt.Errorf("sdk: rust: error reasons %s and %s both become ErrorReason::%s; rename one:\n    errors:\n      rename:\n        %s: <Name>", other, rv.Reason, rv.Variant, rv.Reason)
			}
			variants[rv.Variant] = rv.Reason
			v.Reasons = append(v.Reasons, rv)
		}
	}
	return nil
}
