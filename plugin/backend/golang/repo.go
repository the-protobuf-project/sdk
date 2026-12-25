// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

// repo.go renders everything around the code: go.mod, README.md,
// docs/<service>.md, examples, CHANGELOG.md, LICENSE, NOTICE, the GitHub
// workflows, and api/ (what the repository regenerates itself from).

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/backend/pipeline"
	"github.com/the-protobuf-project/sdk/plugin/version"
)

func (g *gen) repo() ([]genFile, error) {
	v, err := g.view()
	if err != nil {
		return nil, err
	}
	rv := &repoView{
		sdkView: v, Version: g.in.Version, Copyright: g.cfg.License.Copyright, SPDX: g.cfg.License.SPDX,
		Notice: g.cfg.License.Notice, Docs: docsView{Resources: g.cfg.Docs.ResourcesEnabled()},
		GAPICVer: g.goCfg.GAPIC.Version, Event: g.cfg.Publish.Regenerate.Event, Schedule: g.cfg.Publish.Regenerate.Schedule,
		Lint: g.goCfg.Lint, ProxyPath: escapeModulePath(g.module),
		Changelog:   g.cfg.Publish.Changelog == nil || *g.cfg.Publish.Changelog,
		ReadmeTitle: g.cfg.Docs.Title, Intro: strings.TrimSpace(g.cfg.Docs.Intro), Footer: strings.TrimSpace(g.cfg.Docs.Footer),
		Input: g.cfg.Source.Input, References: g.cfg.Source.References, CustomDir: g.goCfg.CustomFiles,
	}
	rv.Layers, rv.ResourceMap = g.layersDiagram(v), g.resourceDiagram(v)
	if rv.ReadmeTitle == "" {
		rv.ReadmeTitle = g.cfg.Title + " Go SDK"
	}
	for _, r := range g.cfg.Docs.Recipes {
		if !r.For("go") {
			continue
		}
		rv.Recipes = append(rv.Recipes, recipeView{Title: r.Title, Body: strings.TrimSpace(r.Body)})
	}
	rv.Plugin = g.cfg.Source.Plugin
	rv.KilnVersion = version.KilnVersion
	if rv.Plugin == "" {
		ver := "latest"
		if g.in.Version != "dev" && g.in.Version != "" {
			ver = "v" + g.in.Version
		}
		rv.Plugin = "github.com/the-protobuf-project/sdk/plugin/cmd/protoc-gen-sdk@" + ver
	}
	deps := map[string]string{}
	for k, val := range defaultDeps {
		deps[k] = val
	}
	for k, val := range g.goCfg.Dependencies {
		deps[k] = val
	}
	for k, val := range deps {
		rv.Deps = append(rv.Deps, [2]string{k, val})
	}
	sort.Slice(rv.Deps, func(i, j int) bool { return rv.Deps[i][0] < rv.Deps[j][0] })
	for _, s := range v.All {
		if s.Modify != nil {
			rv.HasModify = true
		}
	}
	for _, s := range v.Roots {
		sd, err := g.serviceDoc(s)
		if err != nil {
			return nil, err
		}
		rv.Services = append(rv.Services, sd)
	}
	if g.goCfg.ExamplesEnabled() {
		rv.Examples = g.exampleViews(v)
	}
	if g.goCfg.CustomFiles != "" {
		files, err := readTree(g.cfg.Dir, g.goCfg.CustomFiles)
		if err != nil {
			return nil, err
		}
		seen := map[string]bool{}
		for _, f := range files {
			if dir, ok := strings.CutPrefix(filepath.ToSlash(filepath.Dir(f.rel)), "examples/"); ok && !strings.Contains(dir, "/") && strings.HasSuffix(f.rel, ".go") && !seen[dir] {
				seen[dir] = true
				rv.CustomExamples = append(rv.CustomExamples, dir)
			}
		}
		sort.Strings(rv.CustomExamples)
		// A custom example of a service's directory replaces its skeleton.
		var kept []exampleView
		for _, ex := range rv.Examples {
			if !contains(rv.CustomExamples, ex.Dir) {
				kept = append(kept, ex)
			}
		}
		rv.Examples = kept
	}

	rv.SandboxJob = pipeline.Sandbox(g.cfg.Publish.Sandbox, `      - uses: actions/setup-go@v7
        with:
          go-version-file: go.mod
          cache: true
`, `for d in examples/*/; do
  [ -d "$d" ] || continue
  echo "== $d"
  go run "./$d"
done`)
	rv.SandboxDependabot = pipeline.Dependabot(g.cfg.Publish.Sandbox)
	rv.VersionJob = pipeline.Version([]string{"go.mod", "go.sum"})
	rv.Triggers, rv.NotesStep = pipeline.Triggers, pipeline.Notes

	var out []genFile
	extra, err := pipeline.Files(g.cfg)
	if err != nil {
		return nil, err
	}
	extra[pipeline.RegeneratePath] = pipeline.Regenerate("go", g.in.Version, rv.Event, rv.Schedule)
	for _, p := range pipeline.Paths(extra) {
		out = append(out, genFile{path: p, content: extra[p]})
	}
	text := []struct{ tmpl, path string }{
		{"repo/go.mod.tmpl", "go.mod"},
		{"repo/README.md.tmpl", "README.md"},
		{"repo/gitignore.tmpl", ".gitignore"},
		{"ci/ci.yaml.tmpl", ".github/workflows/ci.yaml"},
		{"ci/release.yaml.tmpl", ".github/workflows/release.yaml"},
		{"ci/dependabot.yaml.tmpl", ".github/dependabot.yaml"},
		{"repo/golangci.yaml.tmpl", ".golangci.yaml"},
		{"ci/buf.gen.yaml.tmpl", "api/buf.gen.yaml"},
		{"ci/generate.sh.tmpl", "scripts/generate.sh"},
		{"repo/CONTRIBUTING.md.tmpl", "CONTRIBUTING.md"},
	}
	if rv.Changelog {
		text = append(text, struct{ tmpl, path string }{"repo/CHANGELOG.md.tmpl", "CHANGELOG.md"})
	}
	if rv.Notice {
		text = append(text, struct{ tmpl, path string }{"repo/NOTICE.tmpl", "NOTICE"})
	}
	for _, t := range text {
		b, err := g.renderText(t.tmpl, rv)
		if err != nil {
			return nil, err
		}
		out = append(out, genFile{path: t.path, content: b})
	}
	if rv.Docs.Resources {
		for _, sd := range rv.Services {
			b, err := g.renderText("repo/service.md.tmpl", struct {
				*repoView
				D *serviceDoc
			}{rv, sd})
			if err != nil {
				return nil, err
			}
			out = append(out, genFile{path: sd.S.DocFile, content: b})
		}
	}
	for _, ex := range rv.Examples {
		b, err := g.renderGo("examples/example.go.tmpl", g.module+"/examples/"+ex.Dir, struct {
			*repoView
			E exampleView
		}{rv, ex})
		if err != nil {
			return nil, err
		}
		out = append(out, genFile{path: "examples/" + ex.Dir + "/main.go", content: b})
	}
	lic, err := g.licenseText()
	if err != nil {
		return nil, err
	}
	out = append(out, genFile{path: "LICENSE", content: lic})
	// api/ holds generation inputs, custom Go files among them; a module of
	// its own keeps the root module's go build ./... out of it.
	out = append(out, genFile{path: "api/go.mod", content: []byte("// The generation inputs of " + g.module + ", not a module anyone builds:\n// it exists so the root module's ./... leaves api/ out.\nmodule " + g.module + "/api\n\ngo " + g.goCfg.GoVersion + "\n")})
	// api/: sdk.yaml, for regeneration (api/buf.gen.yaml is a template).
	out = append(out, genFile{path: "api/sdk.yaml", content: g.cfg.Raw})
	out = append(out, genFile{path: "api/.gitignore", content: []byte("# Reference images, rebuilt by scripts/generate.sh.\n*.binpb\n")})
	if sc := g.goCfg.GAPIC.ServiceConfig; sc != "" && !filepath.IsAbs(sc) {
		b, err := os.ReadFile(filepath.Join(g.cfg.Dir, sc))
		if err != nil {
			return nil, fmt.Errorf("sdk: languages.go.gapic.service_config: %w", err)
		}
		out = append(out, genFile{path: "api/" + filepath.ToSlash(filepath.Clean(sc)), content: b})
	}
	return out, nil
}
