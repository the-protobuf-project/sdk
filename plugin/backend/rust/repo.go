// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rust

import (
	"path/filepath"
	"sort"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/backend/pipeline"
	"github.com/the-protobuf-project/sdk/plugin/version"
)

// repoView is what the repository templates see.
type repoView struct {
	*view
	Copyright, SPDX                 string
	Notice, Changelog, DocsResource bool
	ReadmeTitle, Intro, Footer      string
	Recipes                         []recipe
	GAPICVersion, Plugin            string
	KilnVersion                     string
	Event, Schedule                 string
	Input                           string
	References                      []refView
	CustomDir                       string
	HasExamples                     bool
	Examples                        []*svcView
	// CustomExamples are the examples custom_files adds ("booking").
	CustomExamples         []string
	ResourceMap            string
	Homepage, Organization string
	// The workflows' parts shared by every language (package pipeline).
	SandboxJob, SandboxDependabot, VersionJob, Triggers, NotesStep string
}

type recipe struct{ Title, Body string }

type refView struct{ Module, Image string }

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
		GAPICVersion: g.rCfg.GAPIC.Version, Event: g.cfg.Publish.Regenerate.Event, Schedule: g.cfg.Publish.Regenerate.Schedule,
		Input: g.cfg.Source.Input, CustomDir: g.rCfg.CustomFiles,
		Homepage: g.cfg.Homepage, Organization: g.cfg.Organization,
	}
	if rv.ReadmeTitle == "" {
		rv.ReadmeTitle = g.cfg.Title + " Rust SDK"
	}
	for _, r := range g.cfg.Docs.Recipes {
		if r.For("rust") {
			rv.Recipes = append(rv.Recipes, recipe{Title: r.Title, Body: strings.TrimSpace(r.Body)})
		}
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
	if g.rCfg.ExamplesEnabled() {
		rv.Examples = v.Visible
	}
	rv.HasExamples = len(rv.Examples) > 0
	if c := g.rCfg.CustomFiles; c != "" {
		m, _ := filepath.Glob(filepath.Join(g.cfg.Dir, c, "examples", "*.rs"))
		for _, f := range m {
			rv.CustomExamples = append(rv.CustomExamples, strings.TrimSuffix(filepath.Base(f), ".rs"))
		}
		sort.Strings(rv.CustomExamples)
	}
	rv.HasExamples = len(rv.Examples)+len(rv.CustomExamples) > 0
	rv.ResourceMap = g.resourceDiagram()

	toolchain := `      - uses: dtolnay/rust-toolchain@stable
      - uses: Swatinem/rust-cache@v2
`
	rv.SandboxJob = pipeline.Sandbox(g.cfg.Publish.Sandbox, toolchain, `for f in examples/*.rs; do
  [ -f "$f" ] || continue
  echo "== $f"
  cargo run --quiet --example "$(basename "$f" .rs)"
done`)
	rv.SandboxDependabot = pipeline.Dependabot(g.cfg.Publish.Sandbox)
	rv.VersionJob = pipeline.Version([]string{"Cargo.toml"})
	rv.Triggers, rv.NotesStep = pipeline.Triggers, pipeline.Notes

	var out []genFile
	extra, err := pipeline.Files(g.cfg)
	if err != nil {
		return nil, err
	}
	extra[pipeline.RegeneratePath] = pipeline.Regenerate("rust", g.in.Version, rv.Event, rv.Schedule)
	for _, p := range pipeline.Paths(extra) {
		out = append(out, genFile{path: p, content: extra[p]})
	}
	var members []string
	for _, p := range v.Packages {
		members = append(members, p.Dir)
	}
	out = append(out, genFile{path: "Cargo.toml", content: g.workspaceToml(members, true)})
	files := []struct{ tmpl, path string }{
		{"repo/README.md.tmpl", "README.md"},
		{"repo/CONTRIBUTING.md.tmpl", "CONTRIBUTING.md"},
		{"repo/gitignore.tmpl", ".gitignore"},
		{"repo/rustfmt.toml.tmpl", "rustfmt.toml"},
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
		b, err := g.render(t, "examples/example.rs.tmpl", struct {
			*repoView
			S *svcView
		}{rv, s})
		if err != nil {
			return nil, err
		}
		out = append(out, genFile{path: "examples/" + strings.TrimPrefix(s.Module, "r#") + ".rs", content: b})
	}
	lic, err := g.licenseText()
	if err != nil {
		return nil, err
	}
	out = append(out, genFile{path: "LICENSE", content: lic})
	out = append(out, genFile{path: "api/sdk.yaml", content: g.cfg.Raw})
	out = append(out, genFile{path: "api/.gitignore", content: []byte("# Reference images, rebuilt by scripts/generate.sh.\n*.binpb\n")})
	return out, nil
}
