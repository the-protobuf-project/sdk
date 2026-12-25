// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

// repo.go renders everything around the code: package.json and the build,
// lint and test configuration, README.md, docs/<service>.md, examples,
// CHANGELOG.md, LICENSE, NOTICE, CONTRIBUTING.md, the GitHub workflows, and
// api/ (what the repository regenerates itself from).

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/backend/pipeline"
	"github.com/the-protobuf-project/sdk/plugin/config"
	"github.com/the-protobuf-project/sdk/plugin/version"
)

// repoView is what the repository templates see.
type repoView struct {
	*sdkView
	PackageJSON string
	SPDX        string
	Copyright   string
	Notice      bool
	Changelog   bool
	DocsPages   bool
	ReadmeTitle string
	Intro       string
	Footer      string
	Recipes     []config.Recipe
	Input       string
	References  []config.Reference
	Plugin      string
	KilnVersion string
	GAPICVer    string
	Event       string
	Schedule    string
	CustomDir   string
	Examples    []*svcView
	Layers      string
	ResourceMap string
	// RepoURL is https://github.com/<repo>, or empty.
	RepoURL string
	// The workflows' parts shared by every language (package pipeline).
	SandboxJob, SandboxDependabot, VersionJob, Triggers, NotesStep string
}

func (g *gen) repo() ([]genFile, error) {
	v, err := g.view()
	if err != nil {
		return nil, err
	}
	rv := &repoView{
		sdkView: v, SPDX: g.cfg.License.SPDX, Copyright: g.cfg.License.Copyright, Notice: g.cfg.License.Notice,
		Changelog: g.cfg.Publish.Changelog == nil || *g.cfg.Publish.Changelog, DocsPages: g.cfg.Docs.ResourcesEnabled(),
		ReadmeTitle: g.cfg.Docs.Title, Intro: strings.TrimSpace(g.cfg.Docs.Intro), Footer: strings.TrimSpace(g.cfg.Docs.Footer),
		Input: g.cfg.Source.Input, References: g.cfg.Source.References, GAPICVer: g.tsCfg.GAPIC.Version,
		Event: g.cfg.Publish.Regenerate.Event, Schedule: g.cfg.Publish.Regenerate.Schedule, CustomDir: g.tsCfg.CustomFiles,
	}
	if rv.ReadmeTitle == "" {
		rv.ReadmeTitle = g.cfg.Title + " TypeScript SDK"
	}
	for _, r := range g.cfg.Docs.Recipes {
		if !r.For("typescript") {
			continue
		}
		rv.Recipes = append(rv.Recipes, config.Recipe{Title: r.Title, Body: strings.TrimSpace(r.Body)})
	}
	if v.Repo != "" {
		rv.RepoURL = "https://github.com/" + v.Repo
	}
	rv.Plugin = g.cfg.Source.Plugin
	rv.KilnVersion = version.KilnVersion
	if rv.Plugin == "" {
		ver := "latest"
		if g.in.Version != "dev" && g.in.Version != "" && g.in.Version != "test" {
			ver = "v" + g.in.Version
		}
		rv.Plugin = "github.com/the-protobuf-project/sdk/plugin/cmd/protoc-gen-sdk@" + ver
	}
	if g.tsCfg.ExamplesEnabled() {
		rv.Examples = append(rv.Examples, v.Visible...)
	}
	rv.Layers, rv.ResourceMap = g.layersDiagram(v), g.resourceDiagram(v)
	pj, err := g.packageJSON(rv)
	if err != nil {
		return nil, err
	}
	rv.PackageJSON = pj

	rv.SandboxJob = pipeline.Sandbox(g.cfg.Publish.Sandbox, `      - uses: actions/setup-node@v7
        with:
          node-version-file: .nvmrc
          cache: npm
      - run: npm ci
`, `for f in examples/*.ts; do
  [ -f "$f" ] || continue
  echo "== $f"
  npx tsx "$f"
done`)
	rv.SandboxDependabot = pipeline.Dependabot(g.cfg.Publish.Sandbox)
	rv.VersionJob = pipeline.Version([]string{"package.json", "package-lock.json"})
	rv.Triggers, rv.NotesStep = pipeline.Triggers, pipeline.Notes

	var out []genFile
	extra, err := pipeline.Files(g.cfg)
	if err != nil {
		return nil, err
	}
	extra[pipeline.RegeneratePath] = pipeline.Regenerate("typescript", g.in.Version, rv.Event, rv.Schedule)
	for _, p := range pipeline.Paths(extra) {
		out = append(out, genFile{path: p, content: extra[p]})
	}
	text := []struct{ tmpl, path string }{
		{"repo/package.json.tmpl", "package.json"},
		{"repo/tsconfig.json.tmpl", "tsconfig.json"},
		{"repo/tsconfig.build.json.tmpl", "tsconfig.build.json"},
		{"repo/eslint.config.mjs.tmpl", "eslint.config.mjs"},
		{"repo/vitest.config.ts.tmpl", "vitest.config.mts"},
		{"repo/gitignore.tmpl", ".gitignore"},
		{"repo/README.md.tmpl", "README.md"},
		{"repo/CONTRIBUTING.md.tmpl", "CONTRIBUTING.md"},
		{"scripts/build.mjs.tmpl", "scripts/build.mjs"},
		{"scripts/build.d.mts.tmpl", "scripts/build.d.mts"},
		{"ci/generate.sh.tmpl", "scripts/generate.sh"},
		{"ci/ci.yaml.tmpl", ".github/workflows/ci.yaml"},
		{"ci/release.yaml.tmpl", ".github/workflows/release.yaml"},
		{"ci/dependabot.yaml.tmpl", ".github/dependabot.yaml"},
		{"ci/buf.gen.yaml.tmpl", "api/buf.gen.yaml"},
		{"src/internal/gax/shims.d.ts.tmpl", "src/internal/gax/shims.d.ts"},
	}
	if rv.Changelog {
		text = append(text, struct{ tmpl, path string }{"repo/CHANGELOG.md.tmpl", "CHANGELOG.md"})
	}
	if rv.Notice {
		text = append(text, struct{ tmpl, path string }{"repo/NOTICE.tmpl", "NOTICE"})
	}
	for _, t := range text {
		b, err := g.render(t.tmpl, rv)
		if err != nil {
			return nil, err
		}
		out = append(out, genFile{path: t.path, content: b})
	}
	if rv.DocsPages {
		for _, s := range v.Roots {
			b, err := g.render("repo/service.md.tmpl", struct {
				*repoView
				S *svcView
			}{rv, s})
			if err != nil {
				return nil, err
			}
			out = append(out, genFile{path: s.DocFile, content: b})
		}
	}
	for _, s := range rv.Examples {
		b, err := g.render("examples/example.ts.tmpl", struct {
			*repoView
			S *svcView
			E *exampleView
		}{rv, s, g.exampleView(v, s)})
		if err != nil {
			return nil, err
		}
		out = append(out, genFile{path: s.ExampleFile, content: b})
	}
	lic, err := g.licenseText()
	if err != nil {
		return nil, err
	}
	out = append(out,
		genFile{path: "LICENSE", content: lic},
		genFile{path: ".nvmrc", content: []byte(g.tsCfg.NodeVersion + "\n")},
		genFile{path: "api/sdk.yaml", content: g.cfg.Raw},
		genFile{path: "api/.gitignore", content: []byte("# Reference images, rebuilt by scripts/generate.sh.\n*.binpb\n")},
	)
	if sc := g.tsCfg.GAPIC.ServiceConfig; sc != "" && !filepath.IsAbs(sc) {
		b, err := os.ReadFile(filepath.Join(g.cfg.Dir, sc))
		if err != nil {
			return nil, fmt.Errorf("sdk: languages.typescript.gapic.service_config: %w", err)
		}
		out = append(out, genFile{path: "api/" + filepath.ToSlash(filepath.Clean(sc)), content: b})
	}
	return out, nil
}
