// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Load reads and validates sdk.yaml at path.
func Load(path string) (*SDK, error) {
	if path == "" {
		return nil, errors.New("sdk: no config: pass config=<path to sdk.yaml>")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("sdk: read config: %w", err)
	}
	c, err := Parse(b)
	if err != nil {
		return nil, fmt.Errorf("sdk: %s: %w", path, err)
	}
	c.Dir = filepath.Dir(path)
	// Files sdk.yaml names resolve against its directory, known only here.
	if sb := c.Publish.Sandbox; sb != nil {
		if _, err := os.Stat(filepath.Join(c.Dir, sb.Compose)); err != nil {
			return nil, fmt.Errorf("sdk: %s: publish.sandbox.compose: %w", path, err)
		}
	}
	return c, nil
}

// GAPICVersion is the GAPIC generator version lang ("go", "typescript", "rust",
// "python") generates with: sdk.yaml's, else the default.
func (c *SDK) GAPICVersion(lang string) (string, error) {
	switch {
	case lang == "go" && c.Languages.Go != nil:
		return c.Languages.Go.GAPIC.Version, nil
	case lang == "typescript" && c.Languages.TypeScript != nil:
		return c.Languages.TypeScript.GAPIC.Version, nil
	case lang == "python" && c.Languages.Python != nil:
		return c.Languages.Python.GAPIC.Version, nil
	case lang == "rust" && c.Languages.Rust != nil:
		return c.Languages.Rust.GAPIC.Version, nil
	}
	return "", fmt.Errorf("sdk: languages.%s is not configured", lang)
}

// Parse decodes and validates sdk.yaml's bytes. Unknown keys are errors, so
// a typo fails instead of being ignored.
func Parse(b []byte) (*SDK, error) {
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	c := &SDK{}
	if err := dec.Decode(c); err != nil {
		return nil, err
	}
	c.Raw = b
	c.defaults()
	if err := c.validate(); err != nil {
		return nil, err
	}
	return c, nil
}
