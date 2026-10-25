// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"regexp"
	"strconv"
	"strings"
)

// Defaults of languages.python.
const (
	DefaultPythonVersion = "3.10"
	DefaultPythonGAPIC   = "protoc-gen-python_gapic"
	// DefaultPythonGAPICVersion is the gapic-generator release the generated
	// repository's regenerate workflow installs (pip install
	// gapic-generator==<version>).
	DefaultPythonGAPICVersion = "1.43.1"
)

func (p *Python) defaults(c *SDK) {
	if p.Module == "" {
		p.Module = strings.ReplaceAll(strings.ReplaceAll(strings.ToLower(p.Package), "-", "_"), ".", "_")
	}
	if p.Client == "" {
		var b strings.Builder
		for _, w := range strings.FieldsFunc(c.Name, func(r rune) bool { return r == '-' || r == '_' }) {
			b.WriteString(strings.ToUpper(w[:1]) + w[1:])
		}
		p.Client = b.String()
	}
	if p.Repository == "" && c.Organization != "" {
		p.Repository = c.Organization + "/" + c.Name + "-python"
	}
	if p.PythonVersion == "" {
		p.PythonVersion = DefaultPythonVersion
	}
	if p.GAPIC.Plugin == "" {
		p.GAPIC.Plugin = DefaultPythonGAPIC
	}
	if p.GAPIC.Version == "" {
		p.GAPIC.Version = DefaultPythonGAPICVersion
	}
}

// ExamplesEnabled reports whether example skeletons are written.
func (p *Python) ExamplesEnabled() bool { return p.Examples == nil || *p.Examples }

var (
	pyDistRE    = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9._-]*[A-Za-z0-9])?$`)
	pyModuleRE  = regexp.MustCompile(`^[a-z_][a-z0-9_]*$`)
	pyVersionRE = regexp.MustCompile(`^3\.(\d+)$`)
)

func (p *Python) validate(add func(string, ...any)) {
	if p.Package == "" {
		add("languages.python.package: required")
	} else if !pyDistRE.MatchString(p.Package) {
		add("languages.python.package: %q is not a PyPI distribution name", p.Package)
	}
	if !pyModuleRE.MatchString(p.Module) {
		add("languages.python.module: %q is not a lower-case Python module name", p.Module)
	}
	if !identRE.MatchString(p.Client) {
		add("languages.python.client: %q must be a PascalCase identifier", p.Client)
	}
	if m := pyVersionRE.FindStringSubmatch(p.PythonVersion); m == nil {
		add("languages.python.python_version: %q is not 3.<minor>", p.PythonVersion)
	} else if n, _ := strconv.Atoi(m[1]); n < 10 {
		add("languages.python.python_version: %s is older than 3.10, the oldest the SDK supports", p.PythonVersion)
	}
}
