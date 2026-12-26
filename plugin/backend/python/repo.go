// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package python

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
	t, err := g.templates()
	if err != nil {
		return nil, err
	}
	v := g.v
	rv := &repoView{
		view: v, Copyright: g.cfg.License.Copyright, SPDX: g.cfg.License.SPDX, Notice: g.cfg.License.Notice,
		Changelog:    g.cfg.Publish.Changelog == nil || *g.cfg.Publish.Changelog,
		DocsResource: g.cfg.Docs.ResourcesEnabled(),
		ReadmeTitle:  g.cfg.Docs.Title, Intro: strings.TrimSpace(g.cfg.Docs.Intro), Footer: strings.TrimSpace(g.cfg.Docs.Footer),
		GAPICVersion: g.pyCfg.GAPIC.Version, Event: g.cfg.Publish.Regenerate.Event, Schedule: g.cfg.Publish.Regenerate.Schedule,
		Input: g.cfg.Source.Input, CustomDir: g.pyCfg.CustomFiles, DevDeps: devDeps,
		Homepage: g.cfg.Homepage, Organization: g.cfg.Organization,
	}
	if rv.ReadmeTitle == "" {
		rv.ReadmeTitle = g.cfg.Title + " Python SDK"
	}
	for _, r := range g.cfg.Docs.Recipes {
		if !r.For("python") {
			continue
		}
		rv.Recipes = append(rv.Recipes, recipe{Title: r.Title, Body: strings.TrimSpace(r.Body)})
	}
	for _, r := range g.cfg.Source.References {
		rv.References = append(rv.References, refView{Module: r.Module, Image: r.Image})
	}
	rv.Plugin = g.cfg.Source.Plugin
	rv.KilnVersion = version.KilnVersion
	if rv.Plugin == "" {
		ver := "latest"
		if g.in.Version != "dev" && g.in.Version != "" && g.in.Version != "test" {
			ver = "v" + g.in.Version
		}
		if g.in.Version == "test" {
			ver = "vtest"
		}
		rv.Plugin = "github.com/the-protobuf-project/sdk/plugin/cmd/protoc-gen-sdk@" + ver
	}
	deps := map[string]string{}
	for k, val := range defaultDeps {
		deps[k] = val
	}
	for k, val := range g.pyCfg.Dependencies {
		deps[k] = val
	}
	for k, val := range deps {
		rv.Deps = append(rv.Deps, [2]string{k, val})
	}
	sort.Slice(rv.Deps, func(i, j int) bool { return rv.Deps[i][0] < rv.Deps[j][0] })
	if g.pyCfg.ExamplesEnabled() {
		rv.Examples = v.Visible
	}
	rv.HasExamples = len(rv.Examples) > 0
	if c := g.pyCfg.CustomFiles; c != "" {
		if _, err := os.Stat(filepath.Join(g.cfg.Dir, c, "examples")); err == nil {
			rv.HasExamples = true
		}
	}
	rv.ResourceMap = g.resourceDiagram()
	var snippets []string
	for _, m := range []*methodView{v.Sample, v.SampleList} {
		if m != nil {
			snippets = append(snippets, m.SampleArgs)
		}
	}
	_, rv.ReadmeTypes = g.imports(snippets)

	rv.SandboxJob = pipeline.Sandbox(g.cfg.Publish.Sandbox, `      - uses: actions/setup-python@v7
        with:
          python-version: "`+g.pyCfg.PythonVersion+`"
      - run: pip install -e .
`, `for f in examples/*.py; do
  [ -f "$f" ] || continue
  echo "== $f"
  python "$f"
done`)
	rv.SandboxDependabot = pipeline.Dependabot(g.cfg.Publish.Sandbox)
	rv.VersionJob = pipeline.Version([]string{"pyproject.toml"})
	rv.Triggers, rv.NotesStep = pipeline.Triggers, pipeline.Notes

	var out []genFile
	extra, err := pipeline.Files(g.cfg)
	if err != nil {
		return nil, err
	}
	extra[pipeline.RegeneratePath] = pipeline.Regenerate("python", g.in.Version, rv.Event, rv.Schedule)
	for _, p := range pipeline.Paths(extra) {
		out = append(out, genFile{path: p, content: extra[p]})
	}
	files := []struct{ tmpl, path string }{
		{"repo/pyproject.toml.tmpl", "pyproject.toml"},
		{"repo/README.md.tmpl", "README.md"},
		{"repo/CONTRIBUTING.md.tmpl", "CONTRIBUTING.md"},
		{"repo/gitignore.tmpl", ".gitignore"},
		{"ci/ci.yaml.tmpl", ".github/workflows/ci.yaml"},
		{"ci/release.yaml.tmpl", ".github/workflows/release.yaml"},
		{"ci/dependabot.yaml.tmpl", ".github/dependabot.yaml"},
		{"ci/buf.gen.yaml.tmpl", "api/buf.gen.yaml"},
		{"ci/generate.sh.tmpl", "scripts/generate.sh"},
	}
	if rv.Changelog {
		files = append(files, struct{ tmpl, path string }{"repo/CHANGELOG.md.tmpl", "CHANGELOG.md"})
	}
	if rv.Notice {
		files = append(files, struct{ tmpl, path string }{"repo/NOTICE.tmpl", "NOTICE"})
	}
	for _, f := range files {
		b, err := g.render(t, f.tmpl, rv)
		if err != nil {
			return nil, err
		}
		out = append(out, genFile{path: f.path, content: b})
	}
	if rv.DocsResource {
		for _, r := range v.Roots {
			b, err := g.render(t, "repo/service.md.tmpl", struct {
				*repoView
				S *svcView
			}{rv, r})
			if err != nil {
				return nil, err
			}
			out = append(out, genFile{path: r.DocFile, content: b})
		}
	}
	for _, s := range rv.Examples {
		b, err := g.render(t, "examples/example.py.tmpl", struct {
			*repoView
			S *svcView
		}{rv, s})
		if err != nil {
			return nil, err
		}
		out = append(out, genFile{path: "examples/" + s.Module + ".py", content: b})
	}
	lic, err := g.licenseText()
	if err != nil {
		return nil, err
	}
	out = append(out, genFile{path: "LICENSE", content: lic})
	out = append(out, genFile{path: "api/sdk.yaml", content: g.cfg.Raw})
	out = append(out, genFile{path: "api/.gitignore", content: []byte("# Reference images, rebuilt by scripts/generate.sh.\n*.binpb\n")})
	if sc := g.pyCfg.GAPIC.ServiceConfig; sc != "" && !filepath.IsAbs(sc) {
		b, err := os.ReadFile(filepath.Join(g.cfg.Dir, sc))
		if err != nil {
			return nil, fmt.Errorf("sdk: languages.python.gapic.service_config: %w", err)
		}
		out = append(out, genFile{path: "api/" + filepath.ToSlash(filepath.Clean(sc)), content: b})
	}
	return out, nil
}
