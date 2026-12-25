// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package ir

// nametypes.go gives the API's types their SDK names.

import (
	"fmt"
	"sort"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/config"
)

// nameTypes gives every top-level type its SDK name: sdk.yaml's rename
// first, then the collision rules, in order, to names two packages declare.
// Nested types follow their top-level ancestor.
func (b *builder) nameTypes() error {
	type decl struct{ full, pkg string }
	var decls []*decl
	topNames := map[string]string{} // top-level full name -> SDK name
	for _, m := range b.api.Messages {
		if len(m.Path) == 0 {
			decls = append(decls, &decl{full: m.FullName, pkg: m.Package})
		}
	}
	for _, e := range b.api.Enums {
		if len(e.Path) == 0 {
			decls = append(decls, &decl{full: e.FullName, pkg: e.Package})
		}
	}
	for _, d := range decls {
		name := d.full[strings.LastIndex(d.full, ".")+1:]
		if n, ok := b.cfg.Naming.Rename[d.full]; ok {
			name = n
		}
		topNames[d.full] = name
	}
	for full := range b.cfg.Naming.Rename {
		if _, ok := topNames[full]; !ok {
			b.api.Warnings = append(b.api.Warnings, fmt.Sprintf("naming.rename: %s is not a top-level type of the API; ignored", full))
		}
	}
	matches := func(rule config.CollisionRule, pkg string) bool {
		if p, ok := strings.CutSuffix(rule.Package, ".*"); ok {
			return pkg == p || strings.HasPrefix(pkg, p+".")
		}
		return pkg == rule.Package
	}
	collisions := func() map[string][]*decl {
		by := map[string][]*decl{}
		for _, d := range decls {
			by[topNames[d.full]] = append(by[topNames[d.full]], d)
		}
		for n, ds := range by {
			if len(ds) < 2 {
				delete(by, n)
			}
		}
		return by
	}
	for _, rule := range b.cfg.Naming.Collisions {
		if rule.All {
			for _, d := range decls {
				if matches(rule, d.pkg) {
					if _, renamed := b.cfg.Naming.Rename[d.full]; !renamed {
						topNames[d.full] = rule.Prefix + topNames[d.full]
					}
				}
			}
			continue
		}
		for _, ds := range collisions() {
			for _, d := range ds {
				if matches(rule, d.pkg) {
					topNames[d.full] = rule.Prefix + topNames[d.full]
				}
			}
		}
	}
	if left := collisions(); len(left) > 0 && b.opts.Flatten {
		var lines []string
		for n, ds := range left {
			var fulls []string
			for _, d := range ds {
				fulls = append(fulls, d.full)
			}
			sort.Strings(fulls)
			lines = append(lines, fmt.Sprintf("%s is declared by %s", n, strings.Join(fulls, ", ")))
		}
		sort.Strings(lines)
		return fmt.Errorf("sdk: type names collide in the SDK's one namespace:\n  %s\n"+
			"resolve each in sdk.yaml, either with a prefix for one package's colliding names:\n"+
			"  naming:\n    collisions:\n      - {package: <proto package>, prefix: <Prefix>}\n"+
			"or by renaming one type:\n  naming:\n    rename:\n      <full name>: <NewName>",
			strings.Join(lines, "\n  "))
	}
	for _, m := range b.api.Messages {
		top := m.FullName
		if len(m.Path) > 0 {
			top = strings.TrimSuffix(m.FullName, "."+strings.Join(m.Path, "."))
		}
		m.Name = topNames[top]
	}
	for _, e := range b.api.Enums {
		top := e.FullName
		if len(e.Path) > 0 {
			top = strings.TrimSuffix(e.FullName, "."+strings.Join(e.Path, "."))
		}
		e.Name = topNames[top]
	}
	return nil
}
