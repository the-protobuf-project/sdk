// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package ir

// checknames.go refuses names that collide in the SDK's namespace.

import (
	"fmt"
	"strings"
)

// checkNames refuses an SDK whose service type names collide with each
// other, with an API type, or with a name the backend reserves.
func (b *builder) checkNames() error {
	taken := map[string]string{}
	for _, r := range b.opts.Reserved {
		taken[r] = "a name the SDK itself declares"
	}
	for _, m := range b.api.Messages {
		if len(m.Path) == 0 && b.opts.Flatten {
			if what, ok := taken[m.Name]; ok {
				return fmt.Errorf("sdk: message %s takes the name %s, already %s; rename it in sdk.yaml:\n  naming:\n    rename:\n      %s: <NewName>", m.FullName, m.Name, what, m.FullName)
			}
			taken[m.Name] = "message " + m.FullName
		}
	}
	for _, e := range b.api.Enums {
		if len(e.Path) == 0 && b.opts.Flatten {
			if what, ok := taken[e.Name]; ok {
				return fmt.Errorf("sdk: enum %s takes the name %s, already %s; rename it in sdk.yaml:\n  naming:\n    rename:\n      %s: <NewName>", e.FullName, e.Name, what, e.FullName)
			}
			taken[e.Name] = "enum " + e.FullName
		}
	}
	var err error
	b.api.Walk(func(s *Service) {
		if err != nil {
			return
		}
		if what, ok := taken[s.TypeName]; ok {
			err = fmt.Errorf("sdk: service %s (%s) takes the type name %s, already %s; set type: for it in sdk.yaml", strings.Join(s.Path, "."), s.Proto, s.TypeName, what)
			return
		}
		taken[s.TypeName] = "service " + strings.Join(s.Path, ".")
	})
	return err
}
