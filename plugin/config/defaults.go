// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"strings"
)

func (c *SDK) defaults() {
	if c.Version == 0 {
		c.Version = 1
	}
	if c.Title == "" {
		c.Title = c.Name
	}
	if c.License.SPDX == "" {
		c.License.SPDX = "Apache-2.0"
	}
	if c.Client.EnvPrefix == "" {
		c.Client.EnvPrefix = strings.ToUpper(strings.ReplaceAll(c.Name, "-", "_"))
	}
	if c.Client.Auth.Type == "" {
		c.Client.Auth.Type = AuthNone
	}
	switch c.Client.Auth.Type {
	case AuthAPIKey:
		if c.Client.Auth.Header == "" {
			c.Client.Auth.Header = "x-api-key"
		}
		if c.Client.Auth.Env == "" {
			c.Client.Auth.Env = c.Client.EnvPrefix + "_API_KEY"
		}
	case AuthBearer:
		c.Client.Auth.Header = "authorization"
		if c.Client.Auth.Env == "" {
			c.Client.Auth.Env = c.Client.EnvPrefix + "_TOKEN"
		}
	}
	if c.Publish.Regenerate.Event == "" {
		c.Publish.Regenerate.Event = "api-release"
	}
	if c.Publish.Regenerate.Schedule == "" {
		c.Publish.Regenerate.Schedule = "0 6 * * 1"
	}
	if g := c.Languages.Go; g != nil {
		if g.Package == "" {
			g.Package = strings.ReplaceAll(strings.ToLower(c.Name), "-", "")
		}
		if g.Repository == "" {
			g.Repository = strings.TrimPrefix(g.Module, "github.com/")
		}
		if g.GoVersion == "" {
			g.GoVersion = "1.26"
		}
		if g.Output == "" {
			g.Output = OutputSDK
		}
		if g.GAPIC.Plugin == "" {
			g.GAPIC.Plugin = "protoc-gen-go_gapic"
		}
		if g.GAPIC.Version == "" {
			g.GAPIC.Version = "0.65.0"
		}
		if g.Lint == "" {
			g.Lint = "latest"
		}
	}
	if p := c.Languages.Python; p != nil {
		p.defaults(c)
	}
	if t := c.Languages.TypeScript; t != nil {
		t.defaults(c)
	}
	if r := c.Languages.Rust; r != nil {
		r.defaults(c)
	}
}
