// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package typescript is the TypeScript backend: it renders an ir.API as a
// complete npm package repository in the style of anthropic-sdk-typescript
// (Stainless), on top of GAPIC TypeScript (protoc-gen-typescript_gapic) and
// google-gax.
//
// The repository's layout:
//
//	src/index.ts             the package root: the client, every API type,
//	                         the errors, pagination and option types
//	src/client.ts            the client class (new Acme({...})), one property
//	                         per service
//	src/resources/<key>.ts   one class per service node (ShelfService,
//	                         ShelfBookService …)
//	src/types.ts             every API message and enum as TypeScript types
//	src/errors.ts            <Client>Error and its subclasses by gRPC code,
//	                         error reason constants and type guards
//	src/core/                options, transport (GAPIC/google-gax wiring,
//	                         retries, cancellation), pagination
//	src/internal/gapic/      GAPIC's clients per proto package, as GAPIC
//	                         writes them, and the protobuf.js descriptors
//	                         (protos.json) they load
//	test/, examples/, docs/, scripts/, README.md, CHANGELOG.md, LICENSE,
//	NOTICE, .github/, api/ (what the repository regenerates itself from)
//
// Transport: in Node.js, GAPIC's native gRPC (@grpc/grpc-js through
// google-gax); in browsers (and wherever Node.js is absent), GAPIC's
// fallback mode: REST/JSON over fetch, sent along each method's
// google.api.http binding. The client picks by environment; transport:
// 'rest' or 'grpc' forces one.
package typescript

import (
	"fmt"
	"os/exec"

	"github.com/the-protobuf-project/sdk/plugin/backend"
	"github.com/the-protobuf-project/sdk/plugin/config"
	"github.com/the-protobuf-project/sdk/plugin/ir"
)

// Backend is the TypeScript backend.
type Backend struct{}

// Name implements backend.Backend.
func (Backend) Name() string { return "typescript" }

// Flatten implements backend.Backend: every API type is exported from the
// package root, so names must not collide across proto packages.
func (Backend) Flatten() bool { return true }

// Reserved implements backend.Backend: the names the package root exports
// itself, and the JavaScript globals the generated sources refer to.
func (Backend) Reserved(cfg *config.SDK) []string {
	client := "Client"
	if t := cfg.Languages.TypeScript; t != nil && t.Client != "" {
		client = t.Client
	}
	out := []string{
		client, client + "Error", client + "Options",
		"ClientOptions", "ServiceOptions", "RequestOptions", "Transport",
		"Page", "PagePromise", "PartialMessage", "FieldViolation", "ErrorReasons", "StatusCode",
		// JavaScript globals the generated code names.
		"Array", "BigInt", "Boolean", "Date", "Error", "Function", "JSON", "Map", "Math", "Number",
		"Object", "Promise", "Record", "Set", "String", "Symbol", "Uint8Array", "AbortSignal",
	}
	for _, c := range grpcCodes {
		if c.Class != "" {
			out = append(out, c.Class)
		}
	}
	return out
}

// genFile is one rendered file.
type genFile struct {
	path    string
	content []byte
}

// gen is one TypeScript generation run.
type gen struct {
	in    *backend.Input
	api   *ir.API
	cfg   *config.SDK
	tsCfg *config.TypeScript

	// gapicPlugin is the protoc-gen-typescript_gapic executable; empty when
	// GAPIC is off (gapic=off), which only the golden tests do: the facade
	// is then generated from GAPIC's naming rules instead of its output.
	gapicPlugin string
	gapics      []*gapicPackage

	types *typeSet
	v     *sdkView
}

// Generate implements backend.Backend.
func (Backend) Generate(in *backend.Input) ([]backend.File, error) {
	tsCfg := in.Config.Languages.TypeScript
	if tsCfg == nil {
		return nil, fmt.Errorf("sdk: lang=typescript needs languages.typescript in sdk.yaml (at least its package)")
	}
	g := &gen{in: in, api: in.API, cfg: in.Config, tsCfg: tsCfg}
	switch p := in.Params["gapic"]; p {
	case "off":
	case "":
		g.gapicPlugin = tsCfg.GAPIC.Plugin
	default:
		g.gapicPlugin = p
	}
	if err := g.check(); err != nil {
		return nil, err
	}
	ts, err := newTypeSet(g.api, in.Request, in.Config)
	if err != nil {
		return nil, err
	}
	g.types = ts

	// protos.json is built first: it refuses an editions file, and no GAPIC
	// program may run before that.
	protos, err := g.protosFiles()
	if err != nil {
		return nil, err
	}
	if g.gapicPlugin != "" {
		if _, err := exec.LookPath(g.gapicPlugin); err != nil {
			return nil, fmt.Errorf("sdk: typescript: GAPIC plugin %q not found: %v\n"+
				"install it (brew install the-protobuf-project/tap/protoc-gen-typescript-gapic, or the\n"+
				"ts-v%s release of github.com/the-protobuf-project/gapic), or set\n"+
				"languages.typescript.gapic.plugin / the gapic= parameter", g.gapicPlugin, err, tsCfg.GAPIC.Version)
		}
	}
	var files []genFile
	g.gapics = g.gapicPackages()
	for _, p := range g.gapics {
		if g.gapicPlugin == "" {
			g.computeClients(p)
			continue
		}
		gf, err := g.runGAPIC(p)
		if err != nil {
			return nil, err
		}
		files = append(files, gf...)
	}
	files = append(files, protos...)

	src, err := g.sources()
	if err != nil {
		return nil, err
	}
	files = append(files, src...)

	repo, err := g.repo()
	if err != nil {
		return nil, err
	}
	files = append(files, repo...)
	return g.finish(files)
}
