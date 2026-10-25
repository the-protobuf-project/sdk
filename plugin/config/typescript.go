// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"regexp"
	"strings"
)

// Defaults of languages.typescript.
const (
	DefaultNodeVersion = "22"
	DefaultTSGAPIC     = "protoc-gen-typescript_gapic"
	// DefaultTSGAPICVersion is the gapic-generator-typescript release the
	// generated repository's regenerate workflow installs (the
	// the-protobuf-project/gapic ts-v<version> release).
	DefaultTSGAPICVersion = "5.3.0"
)

func (t *TypeScript) defaults(c *SDK) {
	if t.Client == "" {
		var b strings.Builder
		for _, w := range strings.FieldsFunc(c.Name, func(r rune) bool { return r == '-' || r == '_' }) {
			b.WriteString(strings.ToUpper(w[:1]) + w[1:])
		}
		t.Client = b.String()
	}
	if t.Repository == "" && c.Organization != "" {
		t.Repository = c.Organization + "/" + c.Name + "-typescript"
	}
	if t.NodeVersion == "" {
		t.NodeVersion = DefaultNodeVersion
	}
	if t.GAPIC.Plugin == "" {
		t.GAPIC.Plugin = DefaultTSGAPIC
	}
	if t.GAPIC.Version == "" {
		t.GAPIC.Version = DefaultTSGAPICVersion
	}
}

var (
	npmNameRE  = regexp.MustCompile(`^(@[a-z0-9][a-z0-9._~-]*/)?[a-z0-9][a-z0-9._~-]*$`)
	nodeVerRE  = regexp.MustCompile(`^\d+$`)
	tsClientRE = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*$`)
)

func (t *TypeScript) validate(add func(string, ...any)) {
	if t.Package == "" {
		add("languages.typescript.package: required")
	} else if !npmNameRE.MatchString(t.Package) {
		add("languages.typescript.package: %q is not an npm package name", t.Package)
	}
	if !tsClientRE.MatchString(t.Client) {
		add("languages.typescript.client: %q must be a PascalCase identifier", t.Client)
	}
	if !nodeVerRE.MatchString(t.NodeVersion) {
		add("languages.typescript.node_version: %q must be a Node.js major version (\"22\")", t.NodeVersion)
	}
}

// ExamplesEnabled reports whether examples are written.
func (t *TypeScript) ExamplesEnabled() bool { return t.Examples == nil || *t.Examples }
