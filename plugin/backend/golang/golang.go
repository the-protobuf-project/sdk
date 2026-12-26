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
