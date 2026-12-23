// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rust

// view.go builds what the templates see from the IR: the client, its
// service tree with Rust names, each method's request and result types, the
// re-exported types, and the error reasons. Names of what librarian
// generates follow its rules (librarian's internal/sidekick/rust/codec.go).

import (
	"sort"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/config"
)

func (g *gen) view() (*view, error) {
	r, c := g.rCfg, g.api.Client
	v := &view{
		Name: g.cfg.Name, Title: g.cfg.Title, Description: strings.TrimSpace(g.cfg.Description),
		Crate: r.Crate, Lib: r.Lib(), Repository: r.Repository, Client: r.Client,
		Version: g.in.Version, RustVersion: r.RustVersion,
		Endpoint: c.Endpoint(), TLS: c.TLS, EnvPrefix: c.EnvPrefix,
		EnvEndpoint: c.EnvPrefix + "_ENDPOINT", EnvInsecure: c.EnvPrefix + "_INSECURE",
		Auth: c.Auth, AuthHeader: c.AuthHeader, AuthEnv: c.AuthEnv,
		MaxRetries: c.MaxRetries, TimeoutMillis: int64(c.TimeoutSeconds * 1000), Codes: grpcCodes,
	}
	switch c.Auth {
	case config.AuthAPIKey:
		v.AuthMethod = "with_api_key"
	case config.AuthBearer:
		v.AuthMethod = "with_token"
	}
	for k, val := range c.Metadata {
		v.Metadata = append(v.Metadata, [2]string{strings.ToLower(k), val})
	}
	sort.Slice(v.Metadata, func(i, j int) bool { return v.Metadata[i][0] < v.Metadata[j][0] })

	// Packages: every proto package whose types are part of the API or
	// that declares a selected service.
	pkgs, err := g.viewPackages(v)
	if err != nil {
		return nil, err
	}

	// The Google packages the API's messages use, by their crates.
	g.viewGoogleCrates(v)

	// Types.
	g.viewTypes(v, pkgs)

	// Services.
	if err := g.viewServices(v, pkgs); err != nil {
		return nil, err
	}

	// Errors.
	if err := g.viewErrors(v); err != nil {
		return nil, err
	}
	return v, nil
}

// librarian's naming (internal/sidekick/rust/codec.go: toSnake, toPascal,
// escapeKeyword), so the facade names what librarian generates.
