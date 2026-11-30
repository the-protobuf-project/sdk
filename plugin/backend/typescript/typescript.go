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
	"sort"
	"strings"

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
	if g.gapicPlugin != "" {
		if _, err := exec.LookPath(g.gapicPlugin); err != nil {
			return nil, fmt.Errorf("sdk: typescript: GAPIC plugin %q not found: %v\n"+
				"install it (brew install the-protobuf-project/tap/protoc-gen-typescript-gapic, or the\n"+
				"ts-v%s release of github.com/the-protobuf-project/gapic), or set\n"+
				"languages.typescript.gapic.plugin / the gapic= parameter", g.gapicPlugin, err, tsCfg.GAPIC.Version)
		}
	}
	if err := g.check(); err != nil {
		return nil, err
	}
	ts, err := newTypeSet(g.api, in.Request, in.Config)
	if err != nil {
		return nil, err
	}
	g.types = ts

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
	protos, err := g.protosFiles()
	if err != nil {
		return nil, err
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

// finish adds the custom files and converts the result.
func (g *gen) finish(files []genFile) ([]backend.File, error) {
	custom, err := g.customFiles()
	if err != nil {
		return nil, err
	}
	byPath := map[string]int{}
	for i, f := range files {
		byPath[f.path] = i
	}
	for _, c := range custom {
		if i, ok := byPath[c.path]; ok {
			files[i] = c
			continue
		}
		files = append(files, c)
	}
	out := make([]backend.File, 0, len(files))
	for _, f := range files {
		out = append(out, backend.File{Path: f.path, Content: f.content})
	}
	return out, nil
}

// methodNames are the names a service class declares itself.
var methodNames = map[string]bool{"withOptions": true, "constructor": true}

// check refuses what the TypeScript backend cannot generate.
func (g *gen) check() error {
	var errs []string
	if t := g.api.Client.Target; t != "" {
		errs = append(errs, fmt.Sprintf("client.endpoint %s is a Unix socket, which the TypeScript backend cannot dial (GAPIC's clients take a host and port, and browsers have no sockets); set host:port in sdk.yaml (the Go and Python SDKs take unix: endpoints)", t))
	}
	g.api.Walk(func(s *ir.Service) {
		fields := map[string]bool{}
		for _, m := range s.Methods {
			name := methodName(m)
			fields[name] = true
			switch {
			case m.Streaming != ir.Unary:
				errs = append(errs, fmt.Sprintf("%s is %s-streaming; the TypeScript backend generates unary methods only. Leave it out:\n    methods:\n      %s: {exclude: true}", m.FullName, m.Streaming, m.FullName))
			case m.LRO:
				errs = append(errs, fmt.Sprintf("%s is long-running; the TypeScript backend does not support google.longrunning yet. Leave it out:\n    methods:\n      %s: {exclude: true}", m.FullName, m.FullName))
			}
			if methodNames[name] || strings.HasPrefix(name, "_") {
				errs = append(errs, fmt.Sprintf("%s becomes %s.%s, a name the TypeScript SDK uses itself; rename it:\n    methods:\n      %s: {name: <Verb>}", m.FullName, strings.Join(s.Path, "."), name, m.FullName))
			}
		}
		for _, c := range s.Children {
			if fields[ir.Camel(c.Name)] {
				errs = append(errs, fmt.Sprintf("%s has both a method and a nested service named %s", strings.Join(s.Path, "."), ir.Camel(c.Name)))
			}
		}
		for _, n := range s.Nested {
			if fields[ir.Camel(n)] {
				errs = append(errs, fmt.Sprintf("%s has both a method and a nested service named %s", strings.Join(s.Path, "."), ir.Camel(n)))
			}
		}
	})
	if len(errs) > 0 {
		sort.Strings(errs)
		return fmt.Errorf("sdk: typescript:\n  %s", strings.Join(errs, "\n  "))
	}
	return nil
}

// methodName is a method's TypeScript name: the AIP verb in lowerCamelCase
// ("create", "list", "batchGet"), or the custom verb ("extend").
func methodName(m *ir.Method) string {
	switch {
	case m.Kind == ir.KindCreate && m.Name == "New":
		return "create"
	case m.Kind == ir.KindBatchCreate && m.Name == "BatchNew":
		return "batchCreate"
	}
	return ir.Camel(m.Name)
}

// customFiles copies languages.typescript.custom_files verbatim, also under
// api/ so the repository can regenerate itself.
func (g *gen) customFiles() ([]genFile, error) {
	if g.tsCfg.CustomFiles == "" {
		return nil, nil
	}
	files, err := readTree(g.cfg.Dir, g.tsCfg.CustomFiles)
	if err != nil {
		return nil, err
	}
	var out []genFile
	for _, f := range files {
		out = append(out, genFile{path: f.rel, content: f.content})
		out = append(out, genFile{path: "api/" + f.src, content: f.content})
	}
	return out, nil
}
