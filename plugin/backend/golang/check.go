// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

import (
	"fmt"
	"sort"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/ir"
)

// check refuses what the Go backend cannot generate.
func (g *gen) check() error {
	var errs []string
	g.api.Walk(func(s *ir.Service) {
		fields := map[string]bool{}
		for _, m := range s.Methods {
			fields[m.Name] = true
			switch {
			case m.Streaming != ir.Unary:
				errs = append(errs, fmt.Sprintf("%s is %s-streaming; the Go backend generates unary methods only. Leave it out:\n    methods:\n      %s: {exclude: true}", m.FullName, m.Streaming, m.FullName))
			case m.LRO:
				errs = append(errs, fmt.Sprintf("%s is long-running; the Go backend does not support google.longrunning yet. Leave it out:\n    methods:\n      %s: {exclude: true}", m.FullName, m.FullName))
			}
			switch m.Name {
			case "WithOptions", "Modify":
				errs = append(errs, fmt.Sprintf("%s becomes %s.%s, a name the Go SDK uses itself; rename it:\n    methods:\n      %s: {name: <Verb>}", m.FullName, strings.Join(s.Path, "."), m.Name, m.FullName))
			}
		}
		for _, c := range s.Children {
			if fields[c.Name] {
				errs = append(errs, fmt.Sprintf("%s has both a method and a nested service named %s", strings.Join(s.Path, "."), c.Name))
			}
		}
		for _, n := range s.Nested {
			if fields[n] {
				errs = append(errs, fmt.Sprintf("%s has both a method and a nested service named %s", strings.Join(s.Path, "."), n))
			}
		}
	})
	// Reason sentinels must not take a code sentinel's name.
	codeNames := map[string]bool{}
	for _, c := range grpcCodes {
		codeNames[c.Go] = true
	}
	seen := map[string]bool{}
	for _, d := range g.api.Errors {
		for _, r := range d.Reasons {
			if seen[r.Name] {
				continue
			}
			seen[r.Name] = true
			if codeNames[r.Name] {
				errs = append(errs, fmt.Sprintf("error reason %s (%s) would be sentinel Err%s, which is a status code's sentinel; rename it:\n    errors:\n      rename:\n        %s: <Name>", r.Reason, d.Domain, r.Name, r.Reason))
			}
		}
	}
	if len(errs) > 0 {
		sort.Strings(errs)
		return fmt.Errorf("sdk: go:\n  %s", strings.Join(errs, "\n  "))
	}
	return nil
}
