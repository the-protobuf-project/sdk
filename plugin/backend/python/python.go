// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package python is the Python backend: it renders an ir.API as a complete
// Python SDK repository in the style of anthropic-sdk-python, on top of
// GAPIC Python (protoc-gen-python_gapic).
//
// The repository's layout:
//
//	src/<module>/__init__.py   the client classes, every API message and
//	                           enum (GAPIC's proto-plus classes, exported
//	                           under their collision-free SDK names), the
//	                           errors and reason constants, the page types
//	src/<module>/_client.py    <Client> and Async<Client>
//	src/<module>/resources/    one module per service: the resource classes
//	                           (client.shelves, client.shelves.books)
//	src/<module>/_base.py      connection, options, retries, errors, required
//	                           fields: what every call goes through
//	src/<module>/_gapic/       GAPIC's clients and proto-plus types per
//	                           proto package, as GAPIC writes them (imports
//	                           re-rooted under _gapic)
//	tests/, examples/, docs/, README.md, CHANGELOG.md, LICENSE, NOTICE,
//	pyproject.toml, .github/, api/ (what the repository regenerates itself
//	from)
//
// The facade calls the GAPIC clients over one gRPC channel per client; the
// API's types are the proto-plus classes GAPIC generates, never wrappers.
package python

import (
	"fmt"
	"os/exec"
	"sort"
	"strings"

	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/the-protobuf-project/sdk/plugin/backend"
	"github.com/the-protobuf-project/sdk/plugin/config"
	"github.com/the-protobuf-project/sdk/plugin/ir"
)

// Backend is the Python backend.
type Backend struct{}

// Name implements backend.Backend.
func (Backend) Name() string { return "python" }

// Flatten implements backend.Backend: every proto package's types are
// exported from the package root, so their names must not collide.
func (Backend) Flatten() bool { return true }

// Reserved implements backend.Backend: the names the package root declares
// besides the API's types.
func (Backend) Reserved(cfg *config.SDK) []string {
	client := "Client"
	if p := cfg.Languages.Python; p != nil && p.Client != "" {
		client = p.Client
	}
	out := []string{
		client, "Async" + client, client + "Error", "ErrorReason", "FieldViolation",
		"SyncPage", "AsyncPage", "AsyncPaginator", "NotGiven", "ServiceOptions",
	}
	for _, c := range grpcCodes {
		out = append(out, c.Class)
	}
	return out
}

// genFile is one rendered file.
type genFile struct {
	path    string
	content []byte
}

// gen is one Python generation run.
type gen struct {
	in    *backend.Input
	api   *ir.API
	cfg   *config.SDK
	pyCfg *config.Python
	// gapicPlugin is the protoc-gen-python_gapic executable; empty when
	// GAPIC is off (gapic=off, golden tests only): the facade is then
	// generated from GAPIC's naming rules alone.
	gapicPlugin string
	// protoFiles maps every message and enum full name of the request to
	// its file and package, for types outside the API (google.type …).
	protoFiles map[string]protoDecl
	v          *view
}

type protoDecl struct{ file, pkg string }

// Generate implements backend.Backend.
func (Backend) Generate(in *backend.Input) ([]backend.File, error) {
	py := in.Config.Languages.Python
	if py == nil {
		return nil, fmt.Errorf("sdk: lang=python needs languages.python in sdk.yaml (at least its package)")
	}
	g := &gen{in: in, api: in.API, cfg: in.Config, pyCfg: py}
	switch p := in.Params["gapic"]; p {
	case "off":
	case "":
		g.gapicPlugin = py.GAPIC.Plugin
	default:
		g.gapicPlugin = p
	}
	if g.gapicPlugin != "" {
		if _, err := exec.LookPath(g.gapicPlugin); err != nil {
			return nil, fmt.Errorf("sdk: python: GAPIC plugin %q not found: %v\n"+
				"install it (brew install the-protobuf-project/tap/protoc-gen-python-gapic, or\n"+
				"pip install gapic-generator==%s), or set languages.python.gapic.plugin / the gapic= parameter",
				g.gapicPlugin, err, py.GAPIC.Version)
		}
	}
	g.indexProtoFiles()
	if err := g.check(); err != nil {
		return nil, err
	}
	v, err := g.view()
	if err != nil {
		return nil, err
	}
	g.v = v

	var files []genFile
	if g.gapicPlugin != "" {
		for _, p := range v.Packages {
			gf, err := g.runGAPIC(p)
			if err != nil {
				return nil, err
			}
			files = append(files, gf...)
		}
		files = append(files, g.gapicInits(files)...)
	}
	pkg, err := g.packageFiles()
	if err != nil {
		return nil, err
	}
	files = append(files, pkg...)
	repo, err := g.repo()
	if err != nil {
		return nil, err
	}
	files = append(files, repo...)
	return g.finish(files)
}

// finish adds the custom files (which win over generated ones of the same
// path) and converts the result.
func (g *gen) finish(files []genFile) ([]backend.File, error) {
	if g.pyCfg.CustomFiles != "" {
		custom, err := readTree(g.cfg.Dir, g.pyCfg.CustomFiles)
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

// facadeNames are attribute names every resource class declares itself.
var facadeNames = map[string]bool{"with_options": true}

// check refuses what the Python backend cannot generate.
func (g *gen) check() error {
	var errs []string
	g.api.Walk(func(s *ir.Service) {
		attrs := map[string]bool{}
		for _, m := range s.Methods {
			name := methodName(m)
			attrs[name] = true
			switch {
			case m.Streaming != ir.Unary:
				errs = append(errs, fmt.Sprintf("%s is %s-streaming; the Python backend generates unary methods only. Leave it out:\n    methods:\n      %s: {exclude: true}", m.FullName, m.Streaming, m.FullName))
			case m.LRO:
				errs = append(errs, fmt.Sprintf("%s is long-running; the Python backend does not support google.longrunning yet. Leave it out:\n    methods:\n      %s: {exclude: true}", m.FullName, m.FullName))
			}
			if facadeNames[name] {
				errs = append(errs, fmt.Sprintf("%s becomes %s.%s, a name the Python SDK uses itself; rename it:\n    methods:\n      %s: {name: <Verb>}", m.FullName, strings.Join(s.Path, "."), name, m.FullName))
			}
		}
		for _, c := range s.Children {
			if attrs[attrName(c.Name)] {
				errs = append(errs, fmt.Sprintf("%s has both a method and a nested service named %s", strings.Join(s.Path, "."), attrName(c.Name)))
			}
		}
		for _, n := range s.Nested {
			if attrs[attrName(n)] {
				errs = append(errs, fmt.Sprintf("%s has both a method and a nested service named %s", strings.Join(s.Path, "."), attrName(n)))
			}
		}
	})
	if len(errs) > 0 {
		sort.Strings(errs)
		return fmt.Errorf("sdk: python:\n  %s", strings.Join(errs, "\n  "))
	}
	return nil
}

// methodName is a method's Python name: AIP verbs as the Python SDKs of
// Stainless spell them (create, get, list, update, delete), custom verbs
// in snake_case.
func methodName(m *ir.Method) string {
	if m.Kind == ir.KindCreate && m.Name == "New" {
		return "create"
	}
	return ident(ir.Snake(m.Name))
}

// attrName is a service node's attribute on its parent: "Shelves" gives
// "shelves".
func attrName(name string) string { return ident(ir.Snake(name)) }

// indexProtoFiles records where every message and enum of the request is
// declared.
func (g *gen) indexProtoFiles() {
	g.protoFiles = map[string]protoDecl{}
	for _, f := range g.in.Request.GetProtoFile() {
		d := protoDecl{file: f.GetName(), pkg: f.GetPackage()}
		prefix := f.GetPackage()
		for _, e := range f.GetEnumType() {
			g.protoFiles[join(prefix, e.GetName())] = d
		}
		for _, m := range f.GetMessageType() {
			g.indexMessage(join(prefix, m.GetName()), m, d)
		}
	}
}

func (g *gen) indexMessage(full string, m *descriptorpb.DescriptorProto, d protoDecl) {
	g.protoFiles[full] = d
	for _, e := range m.GetEnumType() {
		g.protoFiles[full+"."+e.GetName()] = d
	}
	for _, n := range m.GetNestedType() {
		g.indexMessage(full+"."+n.GetName(), n, d)
	}
}

func join(prefix, name string) string {
	if prefix == "" {
		return name
	}
	return prefix + "." + name
}
