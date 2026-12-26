// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

import (
	"encoding/json"
	"sort"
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
