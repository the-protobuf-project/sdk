// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rust

import (
	"fmt"
	"sort"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/ir"
)

// facadeNames are method names every service type declares itself.
var facadeNames = map[string]bool{"with_timeout": true, "with_max_retries": true, "clone": true}

// check refuses what the Rust backend cannot generate.
func (g *gen) check() error {
	var errs []string
	if t := g.api.Client.Target; t != "" {
		errs = append(errs, fmt.Sprintf("client.endpoint %s is a Unix socket, which the Rust backend cannot dial (its GAPIC clients reach the API over HTTP); set host:port in sdk.yaml (the Go and Python SDKs take unix: endpoints)", t))
	}
	g.api.Walk(func(s *ir.Service) {
		names := map[string]bool{}
		for _, m := range s.Methods {
			name := methodName(m)
			names[name] = true
			if m.Pagination != nil {
				names[name+"_auto_paging"] = true
			}
			switch {
			case m.Streaming != ir.Unary:
				errs = append(errs, fmt.Sprintf("%s is %s-streaming; the Rust backend generates unary methods only. Leave it out:\n    methods:\n      %s: {exclude: true}", m.FullName, m.Streaming, m.FullName))
			case m.LRO:
				errs = append(errs, fmt.Sprintf("%s is long-running; the Rust backend does not support google.longrunning yet. Leave it out:\n    methods:\n      %s: {exclude: true}", m.FullName, m.FullName))
			}
			if facadeNames[name] {
				errs = append(errs, fmt.Sprintf("%s becomes %s.%s, a name the Rust SDK uses itself; rename it:\n    methods:\n      %s: {name: <Verb>}", m.FullName, strings.Join(s.Path, "."), name, m.FullName))
			}
		}
		for _, c := range s.Children {
			if names[fieldName(c.Name)] {
				errs = append(errs, fmt.Sprintf("%s has both a method and a nested service named %s", strings.Join(s.Path, "."), fieldName(c.Name)))
			}
		}
		for _, n := range s.Nested {
			if names[fieldName(n)] {
				errs = append(errs, fmt.Sprintf("%s has both a method and a nested service named %s", strings.Join(s.Path, "."), fieldName(n)))
			}
		}
	})
	if len(errs) > 0 {
		sort.Strings(errs)
		return fmt.Errorf("sdk: rust:\n  %s", strings.Join(errs, "\n  "))
	}
	return nil
}
