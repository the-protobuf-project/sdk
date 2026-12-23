// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package python

import (
	"fmt"
	"sort"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/ir"
)

// facadeNames are attribute names every resource class declares itself.
var facadeNames = map[string]bool{"with_options": true}

// check refuses what the Python backend cannot generate.
func (g *gen) check() error {
	var errs []string
	g.api.Walk(func(s *ir.Service) {
		attrs := map[string]bool{}
		for _, m := range s.Methods {
			name := methodName(m)
			attrs[name] = true
			switch {
			case m.Streaming != ir.Unary:
				errs = append(errs, fmt.Sprintf("%s is %s-streaming; the Python backend generates unary methods only. Leave it out:\n    methods:\n      %s: {exclude: true}", m.FullName, m.Streaming, m.FullName))
			case m.LRO:
				errs = append(errs, fmt.Sprintf("%s is long-running; the Python backend does not support google.longrunning yet. Leave it out:\n    methods:\n      %s: {exclude: true}", m.FullName, m.FullName))
			}
			if facadeNames[name] {
				errs = append(errs, fmt.Sprintf("%s becomes %s.%s, a name the Python SDK uses itself; rename it:\n    methods:\n      %s: {name: <Verb>}", m.FullName, strings.Join(s.Path, "."), name, m.FullName))
			}
		}
		for _, c := range s.Children {
			if attrs[attrName(c.Name)] {
				errs = append(errs, fmt.Sprintf("%s has both a method and a nested service named %s", strings.Join(s.Path, "."), attrName(c.Name)))
			}
		}
		for _, n := range s.Nested {
			if attrs[attrName(n)] {
				errs = append(errs, fmt.Sprintf("%s has both a method and a nested service named %s", strings.Join(s.Path, "."), attrName(n)))
			}
		}
	})
	if len(errs) > 0 {
		sort.Strings(errs)
		return fmt.Errorf("sdk: python:\n  %s", strings.Join(errs, "\n  "))
	}
	return nil
}
