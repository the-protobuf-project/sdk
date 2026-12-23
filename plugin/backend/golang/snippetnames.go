// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

import (
	"regexp"
	"sort"
	"strings"

	"google.golang.org/protobuf/compiler/protogen"
)

// snippetPackages are the packages snippet values may use, by name.
var snippetPackages = map[string]string{
	"timestamppb": "google.golang.org/protobuf/types/known/timestamppb",
	"durationpb":  "google.golang.org/protobuf/types/known/durationpb",
	"structpb":    "google.golang.org/protobuf/types/known/structpb",
	"fieldmaskpb": "google.golang.org/protobuf/types/known/fieldmaskpb",
	"interval":    "google.golang.org/genproto/googleapis/type/interval",
	"date":        "google.golang.org/genproto/googleapis/type/date",
	"datetime":    "google.golang.org/genproto/googleapis/type/datetime",
	"time":        "time",
}

var snippetQualifier = regexp.MustCompile(`\b([a-z][a-z0-9]*)\.[A-Z]`)

// snippetImports are the import paths code needs besides the root package:
// the SDK's type packages and the packages of snippetPackages it names.
func (g *gen) snippetImports(code string) []string {
	byName := map[string]string{}
	for path, name := range g.types.pkgName {
		if strings.HasPrefix(path, g.module+"/") {
			byName[name] = path
		}
	}
	seen := map[string]bool{}
	var out []string
	for _, m := range snippetQualifier.FindAllStringSubmatch(code, -1) {
		path, ok := byName[m[1]]
		if !ok {
			path, ok = snippetPackages[m[1]]
		}
		if ok && !seen[path] {
			seen[path] = true
			out = append(out, path)
		}
	}
	if strings.Contains(code, "time.Minute") || strings.Contains(code, "time.Now") {
		if !seen["time"] {
			out = append(out, "time")
		}
	}
	sort.Strings(out)
	return out
}

// goName is a type's Go name as the root package spells it:
// "shoppb.Hold".
func (g *gen) goName(full string) (string, bool) {
	id, ok := g.types.goName[full]
	if !ok {
		return full, false
	}
	return g.qualified(id), true
}

func (g *gen) message(full string) *protogen.Message {
	for _, f := range g.types.plugin.Files {
		var found *protogen.Message
		var walk func(ms []*protogen.Message)
		walk = func(ms []*protogen.Message) {
			for _, m := range ms {
				if string(m.Desc.FullName()) == full {
					found = m
				}
				walk(m.Messages)
			}
		}
		walk(f.Messages)
		if found != nil {
			return found
		}
	}
	return nil
}
