// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var (
	identRE   = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*$`)
	keyRE     = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	nameRE    = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	protoName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)+$`)
)

func (c *SDK) validate() error {
	var errs []string
	add := func(format string, args ...any) { errs = append(errs, fmt.Sprintf(format, args...)) }
	if c.Version != 1 {
		add("version: %d is not supported; use 1", c.Version)
	}
	if !nameRE.MatchString(c.Name) {
		add("name: %q must be lower-case letters, digits and dashes, starting with a letter", c.Name)
	}
	switch c.Client.Auth.Type {
	case AuthNone, AuthBearer, AuthAPIKey:
	default:
		add("client.auth.type: %q is not one of none, bearer, api_key", c.Client.Auth.Type)
	}
	if sb := c.Publish.Sandbox; sb != nil && sb.Compose == "" {
		add("publish.sandbox.compose: required")
	}
	seenProto, seenName := map[string]bool{}, map[string]bool{}
	for i, s := range c.Services {
		if !protoName.MatchString(s.Proto) {
			add("services[%d].proto: %q is not a full proto service name", i, s.Proto)
		}
		if seenProto[s.Proto] {
			add("services[%d].proto: %s is selected twice", i, s.Proto)
		}
		seenProto[s.Proto] = true
		if s.Name != "" {
			if !identRE.MatchString(s.Name) {
				add("services[%d].name: %q must be a PascalCase identifier", i, s.Name)
			}
			if seenName[s.Name] {
				add("services[%d].name: %s names two services", i, s.Name)
			}
			seenName[s.Name] = true
		}
		if s.Key != "" && !keyRE.MatchString(s.Key) {
			add("services[%d].key: %q must be snake_case", i, s.Key)
		}
		if s.Type != "" && !identRE.MatchString(s.Type) {
			add("services[%d].type: %q must be a PascalCase identifier", i, s.Type)
		}
	}
	for full, n := range c.Naming.Rename {
		if !protoName.MatchString(full) {
			add("naming.rename: %q is not a full proto name", full)
		}
		if !identRE.MatchString(n) {
			add("naming.rename[%s]: %q must be a PascalCase identifier", full, n)
		}
	}
	for i, r := range c.Naming.Collisions {
		if r.Package == "" || !identRE.MatchString(r.Prefix) {
			add("naming.collisions[%d]: needs a package and a PascalCase prefix", i)
		}
	}
	for full, m := range c.Methods {
		if !protoName.MatchString(full) {
			add("methods: %q is not a full method name (package.Service.Method)", full)
		}
		if m.Name != "" && !identRE.MatchString(m.Name) {
			add("methods[%s].name: %q must be a PascalCase identifier", full, m.Name)
		}
	}
	if g := c.Languages.Go; g != nil {
		if g.Module == "" {
			add("languages.go.module: required")
		}
		switch g.Output {
		case OutputTypes, OutputGRPC, OutputSDK:
		default:
			add("languages.go.output: %q is not one of types, grpc, sdk", g.Output)
		}
		if !regexp.MustCompile(`^[a-z][a-z0-9_]*$`).MatchString(g.Package) {
			add("languages.go.package: %q is not a Go package name", g.Package)
		}
	}
	if p := c.Languages.Python; p != nil {
		p.validate(add)
	}
	if t := c.Languages.TypeScript; t != nil {
		t.validate(add)
	}
	if r := c.Languages.Rust; r != nil {
		r.validate(add)
	}
	if c.Client.Timeout != "" {
		if _, err := parseDuration(c.Client.Timeout); err != nil {
			add("client.timeout: %v", err)
		}
	}
	if len(errs) > 0 {
		sort.Strings(errs)
		return errors.New("invalid sdk.yaml:\n  " + strings.Join(errs, "\n  "))
	}
	return nil
}

// ServiceByProto finds the selected service with the given full name.
func (c *SDK) ServiceByProto(full string) (Service, bool) {
	for _, s := range c.Services {
		if s.Proto == full {
			return s, true
		}
	}
	return Service{}, false
}

// SandboxCompose is the sandbox's compose file, or nil without a sandbox.
func (c *SDK) SandboxCompose() ([]byte, error) {
	if c.Publish.Sandbox == nil {
		return nil, nil
	}
	return os.ReadFile(filepath.Join(c.Dir, c.Publish.Sandbox.Compose))
}
