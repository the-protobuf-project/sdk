// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

import (
	"fmt"
	"sort"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/ir"
)

// methodNames are the names a service class declares itself.
var methodNames = map[string]bool{"withOptions": true, "constructor": true}

// check refuses what the TypeScript backend cannot generate.
func (g *gen) check() error {
	var errs []string
	if t := g.api.Client.Target; t != "" {
		errs = append(errs, fmt.Sprintf("client.endpoint %s is a Unix socket, which the TypeScript backend cannot dial (GAPIC's clients take a host and port, and browsers have no sockets); set host:port in sdk.yaml (the Go and Python SDKs take unix: endpoints)", t))
	}
	g.api.Walk(func(s *ir.Service) {
		fields := map[string]bool{}
		for _, m := range s.Methods {
			name := methodName(m)
			fields[name] = true
			switch {
			case m.Streaming != ir.Unary:
				errs = append(errs, fmt.Sprintf("%s is %s-streaming; the TypeScript backend generates unary methods only. Leave it out:\n    methods:\n      %s: {exclude: true}", m.FullName, m.Streaming, m.FullName))
			case m.LRO:
				errs = append(errs, fmt.Sprintf("%s is long-running; the TypeScript backend does not support google.longrunning yet. Leave it out:\n    methods:\n      %s: {exclude: true}", m.FullName, m.FullName))
			}
			if methodNames[name] || strings.HasPrefix(name, "_") {
				errs = append(errs, fmt.Sprintf("%s becomes %s.%s, a name the TypeScript SDK uses itself; rename it:\n    methods:\n      %s: {name: <Verb>}", m.FullName, strings.Join(s.Path, "."), name, m.FullName))
			}
		}
		for _, c := range s.Children {
			if fields[ir.Camel(c.Name)] {
				errs = append(errs, fmt.Sprintf("%s has both a method and a nested service named %s", strings.Join(s.Path, "."), ir.Camel(c.Name)))
			}
		}
		for _, n := range s.Nested {
			if fields[ir.Camel(n)] {
				errs = append(errs, fmt.Sprintf("%s has both a method and a nested service named %s", strings.Join(s.Path, "."), ir.Camel(n)))
			}
		}
	})
	if len(errs) > 0 {
		sort.Strings(errs)
		return fmt.Errorf("sdk: typescript:\n  %s", strings.Join(errs, "\n  "))
	}
	return nil
}

// methodName is a method's TypeScript name: the AIP verb in lowerCamelCase
// ("create", "list", "batchGet"), or the custom verb ("extend").
func methodName(m *ir.Method) string {
	switch {
	case m.Kind == ir.KindCreate && m.Name == "New":
		return "create"
	case m.Kind == ir.KindBatchCreate && m.Name == "BatchNew":
		return "batchCreate"
	}
	return ir.Camel(m.Name)
}
