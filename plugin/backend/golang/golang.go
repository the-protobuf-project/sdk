// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package golang is the Go backend: it renders an ir.API as a complete Go
// SDK repository in the style of anthropic-sdk-go, on top of GAPIC.
//
// The repository's layout:
//
//	<module root>          package <name>: the package docs (doc.go) and
//	                       every exported name of service/ as an alias
//	                       (aliases.go), so users import only the root
//	service/               Client, one facade type per service in a file of
//	                       its own (ShelfService and the rest), Error and its
//	                       sentinels, AutoPager
//	pb/<pkg>pb/            the API's messages and enums per proto package
//	                       (protoc-gen-go output) and the name helpers of its
//	                       resources (resource_names.go)
//	option/                RequestOption and its constructors
//	internal/request       the configuration options build up
//	internal/gapic/<pkg>   GAPIC's clients per proto package, and the gRPC
//	                       stubs they call
//	examples/, docs/, README.md, CHANGELOG.md, LICENSE, NOTICE, .github/,
//	api/ (what the repository regenerates itself from)
//
// The facade calls the GAPIC clients; the GAPIC clients call the stubs; the
// stubs carry the pb packages' messages. No import is renamed; the root's
// aliases are type, constant and variable aliases.
package golang

import (
	"fmt"
	"os/exec"
	"sort"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/backend"
	"github.com/the-protobuf-project/sdk/plugin/config"
	"github.com/the-protobuf-project/sdk/plugin/ir"
)

// Backend is the Go backend.
type Backend struct{}

// Name implements backend.Backend.
func (Backend) Name() string { return "go" }

// Flatten implements backend.Backend: each proto package is a Go package
// of its own (pb/<name>pb), so type names never collide.
func (Backend) Flatten() bool { return false }

// Reserved implements backend.Backend: the root package's own declarations,
// which service facade types must not take.
func (Backend) Reserved(cfg *config.SDK) []string {
	return []string{
		"Client", "NewClient", "Error", "FieldViolation", "AsError", "AutoPager",
		"ErrorCode", "ErrorReason", "Option",
	}
}

// genFile is one rendered file.
type genFile struct {
	path    string
	content []byte
}

// gen is one Go generation run.
type gen struct {
	in     *backend.Input
	api    *ir.API
	cfg    *config.SDK
	goCfg  *config.Go
	module string
	pkg    string
	types  *typeSet

	// gapicPlugin is the protoc-gen-go_gapic executable; empty when GAPIC is
	// off (gapic=off), which only the golden tests do: the facade is then
	// generated from GAPIC's naming rules instead of its output.
	gapicPlugin string
	gapics      []*gapicPackage
	// paged records, per GAPIC client method ("ShelfClient.ListShelves"),
	// whether GAPIC pages it; nil when GAPIC is off.
	paged map[string]bool
	// v is the facade view, built once.
	v *sdkView
}

// Generate implements backend.Backend.
func (Backend) Generate(in *backend.Input) ([]backend.File, error) {
	goCfg := in.Config.Languages.Go
	if goCfg == nil {
		return nil, fmt.Errorf("sdk: lang=go needs languages.go in sdk.yaml (at least its module)")
	}
	g := &gen{in: in, api: in.API, cfg: in.Config, goCfg: goCfg, module: goCfg.Module, pkg: goCfg.Package}
	sdk := goCfg.Output == config.OutputSDK
	switch p := in.Params["gapic"]; {
	case !sdk, p == "off":
	case p == "":
		g.gapicPlugin = goCfg.GAPIC.Plugin
	default:
		g.gapicPlugin = p
	}
	if g.gapicPlugin != "" {
		if _, err := exec.LookPath(g.gapicPlugin); err != nil {
			return nil, fmt.Errorf("sdk: go: GAPIC plugin %q not found: %v\n"+
				"install it (brew install the-protobuf-project/tap/protoc-gen-go-gapic, or\n"+
				"go install github.com/googleapis/gapic-generator-go/cmd/protoc-gen-go_gapic@v%s),\n"+
				"or set languages.go.gapic.plugin / the gapic= parameter", g.gapicPlugin, err, goCfg.GAPIC.Version)
		}
	}
	if err := g.check(); err != nil {
		return nil, err
	}
	ts, err := prepareTypes(g.api, in.Request, g.module)
	if err != nil {
		return nil, err
	}
	g.types = ts
	var files []genFile

	pb, err := ts.generate(g.api)
	if err != nil {
		return nil, err
	}
	names, err := ts.resourceNames(g.api)
	if err != nil {
		return nil, err
	}
	pb = append(pb, names...)
	if h := g.licenseHeader("//"); h != "" {
		for i := range pb {
			pb[i].content = append([]byte(h+"\n"), pb[i].content...)
		}
	}
	files = append(files, pb...)

	g.gapics = g.gapicPackages()
	if goCfg.Output == config.OutputTypes {
		base, err := g.baseFiles()
		if err != nil {
			return nil, err
		}
		return g.finish(append(files, base...))
	}
	// gRPC client stubs, beside the messages.
	for _, p := range g.gapics {
		stubs, err := g.stubs(p)
		if err != nil {
			return nil, err
		}
		files = append(files, stubs...)
	}
	if goCfg.Output == config.OutputGRPC {
		base, err := g.baseFiles()
		if err != nil {
			return nil, err
		}
		return g.finish(append(files, base...))
	}
	// The SDK: GAPIC underneath, the client on top, and the repository.
	if g.gapicPlugin != "" {
		g.paged = map[string]bool{}
	}
	for _, p := range g.gapics {
		if g.gapicPlugin == "" {
			g.computeClients(p)
			continue
		}
		gf, err := g.runGAPIC(p)
		if err != nil {
			return nil, err
		}
		g.readPaging(p, gf)
		files = append(files, gf...)
	}

	facade, err := g.facade()
	if err != nil {
		return nil, err
	}
	files = append(files, facade...)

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
	// Custom files win over generated ones of the same path.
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

// check refuses what the Go backend cannot generate.
func (g *gen) check() error {
	var errs []string
	g.api.Walk(func(s *ir.Service) {
		fields := map[string]bool{}
		for _, m := range s.Methods {
			fields[m.Name] = true
			switch {
			case m.Streaming != ir.Unary:
				errs = append(errs, fmt.Sprintf("%s is %s-streaming; the Go backend generates unary methods only. Leave it out:\n    methods:\n      %s: {exclude: true}", m.FullName, m.Streaming, m.FullName))
			case m.LRO:
				errs = append(errs, fmt.Sprintf("%s is long-running; the Go backend does not support google.longrunning yet. Leave it out:\n    methods:\n      %s: {exclude: true}", m.FullName, m.FullName))
			}
			switch m.Name {
			case "WithOptions", "Modify":
				errs = append(errs, fmt.Sprintf("%s becomes %s.%s, a name the Go SDK uses itself; rename it:\n    methods:\n      %s: {name: <Verb>}", m.FullName, strings.Join(s.Path, "."), m.Name, m.FullName))
			}
		}
		for _, c := range s.Children {
			if fields[c.Name] {
				errs = append(errs, fmt.Sprintf("%s has both a method and a nested service named %s", strings.Join(s.Path, "."), c.Name))
			}
		}
		for _, n := range s.Nested {
			if fields[n] {
				errs = append(errs, fmt.Sprintf("%s has both a method and a nested service named %s", strings.Join(s.Path, "."), n))
			}
		}
	})
	// Reason sentinels must not take a code sentinel's name.
	codeNames := map[string]bool{}
	for _, c := range grpcCodes {
		codeNames[c.Go] = true
	}
	seen := map[string]bool{}
	for _, d := range g.api.Errors {
		for _, r := range d.Reasons {
			if seen[r.Name] {
				continue
			}
			seen[r.Name] = true
			if codeNames[r.Name] {
				errs = append(errs, fmt.Sprintf("error reason %s (%s) would be sentinel Err%s, which is a status code's sentinel; rename it:\n    errors:\n      rename:\n        %s: <Name>", r.Reason, d.Domain, r.Name, r.Reason))
			}
		}
	}
	if len(errs) > 0 {
		sort.Strings(errs)
		return fmt.Errorf("sdk: go:\n  %s", strings.Join(errs, "\n  "))
	}
	return nil
}

// computeClients fills a package's client names by GAPIC's rule, when GAPIC
// is not run: the service name without a trailing version or "Service",
// and empty when that equals the package name (client.Client).
func (g *gen) computeClients(p *gapicPackage) {
	for _, s := range g.stubServices(p) {
		p.Clients[s] = reduceServName(s, p.Name) + "Client"
	}
}

func reduceServName(svc, pkg string) string {
	if i := strings.LastIndexByte(svc, 'V'); i >= 0 {
		ver := svc[i+1:] != ""
		for _, r := range svc[i+1:] {
			if r < '0' || r > '9' {
				ver = false
			}
		}
		if ver {
			svc = svc[:i]
		}
	}
	svc = strings.TrimSuffix(svc, "Service")
	if strings.EqualFold(svc, pkg) {
		return ""
	}
	return svc
}

// customFiles copies languages.go.custom_files verbatim, also under api/
// so the repository can regenerate itself.
func (g *gen) customFiles() ([]genFile, error) {
	if g.goCfg.CustomFiles == "" {
		return nil, nil
	}
	files, err := readTree(g.cfg.Dir, g.goCfg.CustomFiles)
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
