// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

// repo.go renders everything around the code: package.json and the build,
// lint and test configuration, README.md, docs/<service>.md, examples,
// CHANGELOG.md, LICENSE, NOTICE, CONTRIBUTING.md, the GitHub workflows, and
// api/ (what the repository regenerates itself from).

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/backend/pipeline"
	"github.com/the-protobuf-project/sdk/plugin/config"
)

// defaultDeps are package.json's dependencies; devDeps its devDependencies.
var (
	defaultDeps = map[string]string{
		"google-gax": "^6.13.0",
	}
	devDeps = map[string]string{
		"@eslint/js":         "^10.0.1",
		"@grpc/grpc-js":      "^1.14.6",
		"@grpc/proto-loader": "^0.8.1",
		"@types/node":        "^22.20.5",
		"buffer":             "^6.0.3",
		"esbuild":            "^0.28.2",
		"eslint":             "^10.13.0",
		"events":             "^3.3.0",
		"process":            "^0.11.10",
		"protobufjs":         "^7.5.4",
		"stream-browserify":  "^3.0.0",
		"typescript":         "^5.9.3",
		"tsx":                "^4.23.15", // runs examples/*.ts
		"typescript-eslint":  "^8.72.0",
		"util":               "^0.12.5",
		"vitest":             "^5.0.5",
	}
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

// packageJSON renders package.json.
func (g *gen) packageJSON(rv *repoView) (string, error) {
	deps := map[string]string{}
	dev := map[string]string{}
	for k, val := range defaultDeps {
		deps[k] = val
	}
	for k, val := range devDeps {
		dev[k] = val
	}
	for k, val := range g.tsCfg.Dependencies {
		if _, ok := dev[k]; ok {
			dev[k] = val
		} else {
			deps[k] = val
		}
	}
	ordered := func(m map[string]string) *jsonObj {
		o := newObj()
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			o.set(k, m[k])
		}
		return o
	}
	p := newObj()
	p.set("name", g.tsCfg.Package)
	p.set("version", "0.1.0")
	if rv.Description != "" {
		p.set("description", rv.Description)
	} else {
		p.set("description", rv.Title+" SDK")
	}
	p.set("license", rv.SPDX)
	if rv.Organization != "" {
		p.set("author", rv.Organization)
	}
	if rv.Homepage != "" {
		p.set("homepage", rv.Homepage)
	} else if rv.RepoURL != "" {
		p.set("homepage", rv.RepoURL+"#readme")
	}
	if rv.RepoURL != "" {
		p.set("repository", newObj().set("type", "git").set("url", "git+"+rv.RepoURL+".git"))
		p.set("bugs", newObj().set("url", rv.RepoURL+"/issues"))
	}
	p.set("keywords", []string{g.cfg.Name, "sdk", "grpc", "api-client"})
	p.set("main", "./dist/index.js")
	p.set("module", "./dist/index.mjs")
	p.set("types", "./dist/types/index.d.ts")
	p.set("browser", newObj().set("./dist/index.js", "./dist/browser.mjs").set("./dist/index.mjs", "./dist/browser.mjs"))
	p.set("exports", newObj().
		set(".", newObj().
			set("types", "./dist/types/index.d.ts").
			set("browser", "./dist/browser.mjs").
			set("import", "./dist/index.mjs").
			set("require", "./dist/index.js")).
		set("./package.json", "./package.json"))
	files := []string{"dist", "README.md", "CHANGELOG.md", "LICENSE"}
	if rv.Notice {
		files = append(files, "NOTICE")
	}
	p.set("files", files)
	p.set("sideEffects", false)
	p.set("engines", newObj().set("node", ">="+g.tsCfg.NodeVersion))
	p.set("scripts", newObj().
		set("build", "node scripts/build.mjs").
		set("typecheck", "tsc -p tsconfig.json").
		set("lint", "eslint .").
		set("test", "vitest run").
		set("prepack", "npm run build"))
	p.set("dependencies", ordered(deps))
	p.set("devDependencies", ordered(dev))
	p.set("publishConfig", newObj().set("access", "public").set("provenance", true))
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// exampleView is what an example shows: a list (or a get) of the service.
type exampleView struct {
	Method *methodView
	List   bool
}

func (g *gen) exampleView(v *sdkView, s *svcView) *exampleView {
	for _, kind := range []string{"list", "get"} {
		for _, m := range s.Methods {
			if string(m.M.Kind) == kind && len(m.Required) == 0 {
				return &exampleView{Method: m, List: m.Paged}
			}
		}
	}
	return &exampleView{}
}

// layersDiagram is the README's Mermaid diagram of the package's layers.
func (g *gen) layersDiagram(v *sdkView) string {
	var b strings.Builder
	b.WriteString("flowchart LR\n")
	b.WriteString("  app([Your code]) --> client[\"new " + v.Client + "()\"]\n")
	b.WriteString("  subgraph facade [\"" + v.Package + ": the SDK\"]\n    client\n")
	for _, s := range v.Visible {
		b.WriteString("    svc_" + s.Key + "[\"client." + s.Field + "<br/>" + s.Class + "\"]\n")
	}
	b.WriteString("  end\n  subgraph gapic [\"src/internal/gapic: GAPIC clients\"]\n")
	for _, p := range v.Gapics {
		b.WriteString("    gapic_" + p.Name + "[\"" + p.Name + "\"]\n")
	}
	b.WriteString("  end\n  gax[\"google-gax\"]\n")
	for _, s := range v.Visible {
		b.WriteString("  client --> svc_" + s.Key + "\n")
		if p := g.gapicFor(s.Node.Package); p != nil {
			b.WriteString("  svc_" + s.Key + " --> gapic_" + p.Name + "\n")
		}
	}
	b.WriteString("  gapic --> gax\n")
	b.WriteString("  gax -- \"gRPC (Node.js)\" --> server[(" + v.Title + " server)]\n")
	b.WriteString("  gax -- \"REST/JSON over fetch (browsers)\" --> gateway[(REST gateway)]\n")
	return b.String()
}

// resourceDiagram is the README's Mermaid diagram of the resource tree.
func (g *gen) resourceDiagram(v *sdkView) string {
	access := map[string]string{}
	for _, s := range v.All {
		if s.Node.Resource != "" && access[s.Node.Resource] == "" {
			access[s.Node.Resource] = "client." + s.Access
		}
	}
	if len(g.api.Resources) == 0 {
		return ""
	}
	id := func(t string) string {
		return strings.NewReplacer(".", "_", "/", "_", "-", "_").Replace(t)
	}
	var b strings.Builder
	b.WriteString("flowchart TD\n")
	for _, r := range g.api.Resources {
		label := r.Type[strings.LastIndex(r.Type, "/")+1:]
		if len(r.Patterns) > 0 {
			label += "<br/><code>" + r.Patterns[0] + "</code>"
		}
		if a := access[r.Type]; a != "" {
			label += "<br/>" + a
		}
		b.WriteString("  " + id(r.Type) + "[\"" + label + "\"]\n")
	}
	for _, r := range g.api.Resources {
		for _, p := range r.Parents {
			if g.api.Resource(p) != nil {
				b.WriteString("  " + id(p) + " --> " + id(r.Type) + "\n")
			}
		}
	}
	return b.String()
}
