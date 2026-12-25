// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package ir

// services.go builds the selected services' trees and the API's resources.

import (
	"fmt"
	"sort"
)

// buildServices builds each selected service's tree.
func (b *builder) buildServices() error {
	byName := map[string]*Service{}
	for i, gs := range b.services {
		sc := b.cfg.Services[i]
		svc, err := b.service(gs, sc)
		if err != nil {
			return err
		}
		if other, ok := byName[svc.Name]; ok {
			return fmt.Errorf("sdk: services %s and %s both take the client field %s; set name: on one in sdk.yaml", other.Proto, svc.Proto, svc.Name)
		}
		byName[svc.Name] = svc
		b.api.Services = append(b.api.Services, svc)
	}
	for i, sc := range b.cfg.Services {
		svc := b.api.Services[i]
		for _, n := range sc.Nest {
			if _, ok := byName[n]; !ok {
				return fmt.Errorf("sdk: services[%s].nest: %s is not the name of a selected service", svc.Name, n)
			}
			if n == svc.Name {
				return fmt.Errorf("sdk: services[%s].nest: a service cannot nest itself", svc.Name)
			}
			svc.Nested = append(svc.Nested, n)
		}
	}
	var types []string
	for _, r := range b.resources {
		types = append(types, r.Type)
	}
	sort.Strings(types)
	used := map[string]bool{}
	b.api.Walk(func(s *Service) {
		if s.Resource != "" {
			used[s.Resource] = true
		}
		for _, m := range s.Methods {
			if m.Resource != "" {
				used[m.Resource] = true
			}
		}
	})
	for _, t := range types {
		if used[t] {
			b.api.Resources = append(b.api.Resources, b.resources[t])
		}
	}
	return nil
}
