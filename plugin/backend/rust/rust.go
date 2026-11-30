// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package rust is the Rust backend: it renders an ir.API as a complete Rust
// SDK repository, a Cargo workspace, on top of librarian, Google's Rust
// GAPIC generator (the one behind google-cloud-rust).
//
// The repository's layout:
//
//	Cargo.toml          the workspace, and the SDK crate at its root
//	src/lib.rs          the crate root: the client, every API message and
//	                    enum (the GAPIC crates' types, re-exported under
//	                    their collision-free SDK names), the errors, Pager
//	src/client.rs       <Client> and its ClientBuilder: endpoint,
//	                    credentials, metadata, timeouts, retries
//	src/<service>.rs    one module per top-level service: the service
//	                    types (client.shelves(), client.shelves().books())
//	src/error.rs        Error, Code, ErrorReason
//	gapic/<crate>/      one GAPIC crate per proto package, as librarian
//	                    writes it (gRPC transport), internal to the SDK
//	tests/, examples/, docs/, README.md, CHANGELOG.md, LICENSE, NOTICE,
//	.github/, api/ (what the repository regenerates itself from)
//
// The facade calls the GAPIC clients; the API's types are the GAPIC crates'
// own, never wrappers.
package rust

import (
	"fmt"
	"os/exec"
	"sort"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/backend"
	"github.com/the-protobuf-project/sdk/plugin/config"
	"github.com/the-protobuf-project/sdk/plugin/ir"
)

// Backend is the Rust backend.
type Backend struct{}

// Name implements backend.Backend.
func (Backend) Name() string { return "rust" }

// Flatten implements backend.Backend: every proto package's types are
// re-exported from the crate root, so their names must not collide.
func (Backend) Flatten() bool { return true }

// Reserved implements backend.Backend: the names the crate root declares
// besides the API's types.
func (Backend) Reserved(cfg *config.SDK) []string {
	client := "Client"
	if r := cfg.Languages.Rust; r != nil && r.Client != "" {
		client = r.Client
	}
	return []string{client, "ClientBuilder", "Error", "Result", "Code", "ErrorReason", "Pager", "Duration"}
}

// genFile is one rendered file.
type genFile struct {
	path    string
	content []byte
}

// gen is one Rust generation run.
type gen struct {
	in   *backend.Input
	api  *ir.API
	cfg  *config.SDK
	rCfg *config.Rust
	// librarian is the librarian executable; empty when GAPIC is off
	// (gapic=off, golden tests only): the facade is then generated from
	// librarian's naming rules alone.
	librarian string
	v         *view
	// gapicDeps are the workspace dependencies librarian's crates use.
	gapicDeps map[string]bool
	// pkgOf maps every message and enum full name of the request to its
	// proto package.
	pkgOf map[string]string
}

// Generate implements backend.Backend.
func (Backend) Generate(in *backend.Input) ([]backend.File, error) {
	r := in.Config.Languages.Rust
	if r == nil {
		return nil, fmt.Errorf("sdk: lang=rust needs languages.rust in sdk.yaml (at least its crate)")
	}
	g := &gen{in: in, api: in.API, cfg: in.Config, rCfg: r}
	switch p := in.Params["gapic"]; p {
	case "off":
	case "":
		g.librarian = r.GAPIC.Plugin
	default:
		g.librarian = p
	}
	if g.librarian != "" {
		if _, err := exec.LookPath(g.librarian); err != nil {
			return nil, fmt.Errorf("sdk: rust: librarian %q not found: %v\n"+
				"install it (brew install the-protobuf-project/tap/librarian, or the rs-v%s release of\n"+
				"the-protobuf-project/gapic), or set languages.rust.gapic.plugin / the gapic= parameter",
				g.librarian, err, r.GAPIC.Version)
		}
	}
	if err := g.check(); err != nil {
		return nil, err
	}
	v, err := g.view()
	if err != nil {
		return nil, err
	}
	g.v = v

	var files []genFile
	if g.librarian != "" {
		gf, err := g.runLibrarian()
		if err != nil {
			return nil, err
		}
		files = append(files, gf...)
	}
	crate, err := g.crateFiles()
	if err != nil {
		return nil, err
	}
	files = append(files, crate...)
	repo, err := g.repo()
	if err != nil {
		return nil, err
	}
	files = append(files, repo...)
	if err := g.format(files); err != nil {
		return nil, err
	}
	return g.finish(files)
}

// finish adds the custom files (which win over generated ones of the same
// path) and converts the result.
func (g *gen) finish(files []genFile) ([]backend.File, error) {
	if g.rCfg.CustomFiles != "" {
		custom, err := readTree(g.cfg.Dir, g.rCfg.CustomFiles)
		if err != nil {
			return nil, err
		}
		byPath := map[string]int{}
		for i, f := range files {
			byPath[f.path] = i
		}
		for _, c := range custom {
			for _, f := range []genFile{{path: c.rel, content: c.content}, {path: "api/" + c.src, content: c.content}} {
				if i, ok := byPath[f.path]; ok {
					files[i] = f
					continue
				}
				byPath[f.path] = len(files)
				files = append(files, f)
			}
		}
	}
	out := make([]backend.File, 0, len(files))
	for _, f := range files {
		out = append(out, backend.File{Path: f.path, Content: f.content})
	}
	return out, nil
}

// facadeNames are method names every service type declares itself.
var facadeNames = map[string]bool{"with_timeout": true, "with_max_retries": true, "clone": true}

// check refuses what the Rust backend cannot generate.
func (g *gen) check() error {
	var errs []string
	if t := g.api.Client.Target; t != "" {
		errs = append(errs, fmt.Sprintf("client.endpoint %s is a Unix socket, which the Rust backend cannot dial (its GAPIC clients reach the API over HTTP); set host:port in sdk.yaml (the Go and Python SDKs take unix: endpoints)", t))
	}
	g.api.Walk(func(s *ir.Service) {
		names := map[string]bool{}
		for _, m := range s.Methods {
			name := methodName(m)
			names[name] = true
			if m.Pagination != nil {
				names[name+"_auto_paging"] = true
			}
			switch {
			case m.Streaming != ir.Unary:
				errs = append(errs, fmt.Sprintf("%s is %s-streaming; the Rust backend generates unary methods only. Leave it out:\n    methods:\n      %s: {exclude: true}", m.FullName, m.Streaming, m.FullName))
			case m.LRO:
				errs = append(errs, fmt.Sprintf("%s is long-running; the Rust backend does not support google.longrunning yet. Leave it out:\n    methods:\n      %s: {exclude: true}", m.FullName, m.FullName))
			}
			if facadeNames[name] {
				errs = append(errs, fmt.Sprintf("%s becomes %s.%s, a name the Rust SDK uses itself; rename it:\n    methods:\n      %s: {name: <Verb>}", m.FullName, strings.Join(s.Path, "."), name, m.FullName))
			}
		}
		for _, c := range s.Children {
			if names[fieldName(c.Name)] {
				errs = append(errs, fmt.Sprintf("%s has both a method and a nested service named %s", strings.Join(s.Path, "."), fieldName(c.Name)))
			}
		}
		for _, n := range s.Nested {
			if names[fieldName(n)] {
				errs = append(errs, fmt.Sprintf("%s has both a method and a nested service named %s", strings.Join(s.Path, "."), fieldName(n)))
			}
		}
	})
	if len(errs) > 0 {
		sort.Strings(errs)
		return fmt.Errorf("sdk: rust:\n  %s", strings.Join(errs, "\n  "))
	}
	return nil
}

// methodName is a method's Rust name: AIP verbs as the other SDKs spell
// them (create, get, list, update, delete), custom verbs in snake_case.
func methodName(m *ir.Method) string {
	if m.Kind == ir.KindCreate && m.Name == "New" {
		return "create"
	}
	return ident(ir.Snake(m.Name))
}

// fieldName is a service node's accessor on its parent: "Shelves" gives
// "shelves".
func fieldName(name string) string { return ident(ir.Snake(name)) }

// keywords are Rust's reserved words, which identifiers escape as r#<word>.
var keywords = map[string]bool{
	"as": true, "async": true, "await": true, "break": true, "const": true, "continue": true, "crate": true,
	"dyn": true, "else": true, "enum": true, "extern": true, "false": true, "fn": true, "for": true, "if": true,
	"impl": true, "in": true, "let": true, "loop": true, "match": true, "mod": true, "move": true, "mut": true,
	"pub": true, "ref": true, "return": true, "self": true, "Self": true, "static": true, "struct": true,
	"super": true, "trait": true, "true": true, "type": true, "unsafe": true, "use": true, "where": true,
	"while": true, "abstract": true, "become": true, "box": true, "do": true, "final": true, "macro": true,
	"override": true, "priv": true, "typeof": true, "unsized": true, "virtual": true, "yield": true, "try": true,
	"gen": true,
}

// ident escapes a Rust keyword.
func ident(s string) string {
	if keywords[s] {
		return "r#" + s
	}
	return s
}
