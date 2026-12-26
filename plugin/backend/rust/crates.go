// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rust

import (
	"regexp"
	"sort"
	"strings"

	"google.golang.org/protobuf/types/descriptorpb"
)

var identRE = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*`)

// uses are the crate root's names (types, nested-type modules, wkt) the
// Rust expressions refer to, sorted: what a snippet imports.
func (v *view) uses(exprs ...string) []string {
	names := map[string]bool{"wkt": true}
	for _, c := range v.GoogleCrates {
		names[c.Lib] = true
	}
	for _, t := range v.Types {
		names[t.Name] = true
		if t.SDKModule != "" {
			names[t.SDKModule] = true
		}
	}
	set := map[string]bool{}
	for _, e := range exprs {
		for _, loc := range identRE.FindAllStringIndex(e, -1) {
			if loc[0] > 0 && (e[loc[0]-1] == '.' || e[loc[0]-1] == ':' || e[loc[0]-1] == '"') {
				continue
			}
			if id := e[loc[0]:loc[1]]; names[id] {
				set[id] = true
			}
		}
	}
	var out []string
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// indexPackage records the package of a file's messages and enums.
func (g *gen) indexPackage(pkg, prefix string, msgs []*descriptorpb.DescriptorProto, enums []*descriptorpb.EnumDescriptorProto) {
	for _, e := range enums {
		g.pkgOf[prefix+"."+e.GetName()] = pkg
	}
	for _, m := range msgs {
		full := prefix + "." + m.GetName()
		g.pkgOf[full] = pkg
		g.indexPackage(pkg, full, m.GetNestedType(), m.GetEnumType())
	}
}

// googleCrateOf is the published crate of a Google proto package other than
// google.protobuf (wkt), or nil.
func googleCrateOf(pkg string) *googleCrate {
	for _, c := range googleCrates {
		if pkg != "" && c.source == pkg && pkg != "google.protobuf" {
			return &googleCrate{Package: pkg, Crate: c.pkg, Lib: strings.ReplaceAll(c.pkg, "-", "_"), Proto: pkg}
		}
	}
	return nil
}
