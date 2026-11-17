// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"regexp"
	"strconv"
	"strings"
)

// Defaults of languages.rust.
const (
	DefaultRustVersion = "1.91"
	DefaultRustGAPIC   = "librarian"
	// DefaultRustGAPICVersion is the librarian release the generated
	// repository's regenerate workflow installs (the-protobuf-project/gapic
	// rs-v<version>).
	DefaultRustGAPICVersion = "0.53.0"
)

func (r *Rust) defaults(c *SDK) {
	if r.Client == "" {
		var b strings.Builder
		for _, w := range strings.FieldsFunc(c.Name, func(r rune) bool { return r == '-' || r == '_' }) {
			b.WriteString(strings.ToUpper(w[:1]) + w[1:])
		}
		r.Client = b.String()
	}
	if r.Repository == "" && c.Organization != "" {
		r.Repository = c.Organization + "/" + c.Name + "-rust"
	}
	if r.RustVersion == "" {
		r.RustVersion = DefaultRustVersion
	}
	if r.GAPIC.Plugin == "" {
		r.GAPIC.Plugin = DefaultRustGAPIC
	}
	if r.GAPIC.Version == "" {
		r.GAPIC.Version = DefaultRustGAPICVersion
	}
}

// ExamplesEnabled reports whether example skeletons are written.
func (r *Rust) ExamplesEnabled() bool { return r.Examples == nil || *r.Examples }

// Lib is the facade crate's library name: the crate with - as _.
func (r *Rust) Lib() string { return strings.ReplaceAll(r.Crate, "-", "_") }

var (
	crateRE       = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)
	rustVersionRE = regexp.MustCompile(`^1\.(\d+)(\.\d+)?$`)
)

func (r *Rust) validate(add func(string, ...any)) {
	if r.Crate == "" {
		add("languages.rust.crate: required")
	} else if !crateRE.MatchString(r.Crate) || len(r.Crate) > 64 {
		add("languages.rust.crate: %q is not a crates.io crate name", r.Crate)
	}
	if r.GAPIC.ServiceConfig != "" {
		add("languages.rust.gapic.service_config: librarian takes no gRPC service config; retries are client.max_retries")
	}
	if !identRE.MatchString(r.Client) {
		add("languages.rust.client: %q must be a PascalCase identifier", r.Client)
	}
	if m := rustVersionRE.FindStringSubmatch(r.RustVersion); m == nil {
		add("languages.rust.rust_version: %q is not 1.<minor>", r.RustVersion)
	} else if n, _ := strconv.Atoi(m[1]); n < 91 {
		add("languages.rust.rust_version: %s is older than 1.91, the oldest the GAPIC crates support", r.RustVersion)
	}
}
