// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"github.com/the-protobuf-project/sdk/plugin/license"
)

func (g *gen) licenseText() ([]byte, error) {
	l := g.cfg.License
	if l.File != "" {
		return os.ReadFile(filepath.Join(g.cfg.Dir, l.File))
	}
	t, ok := license.Text(l.SPDX, l.Copyright)
	if !ok {
		return nil, fmt.Errorf("sdk: license: no built-in text for %s; set license.file", l.SPDX)
	}
	return []byte(t), nil
}

// escapeModulePath is the module proxy's case encoding of a module path.
func escapeModulePath(p string) string {
	var b strings.Builder
	for _, r := range p {
		if unicode.IsUpper(r) {
			b.WriteRune('!')
			b.WriteRune(unicode.ToLower(r))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// treeFile is a file read from a directory tree.
type treeFile struct {
	src     string // relative to the config directory
	rel     string // relative to the tree's root
	content []byte
}

// readTree reads every file under dir/sub.
func readTree(dir, sub string) ([]treeFile, error) {
	root := filepath.Join(dir, sub)
	var out []treeFile
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() == ".DS_Store" {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		src, _ := filepath.Rel(dir, p)
		out = append(out, treeFile{src: filepath.ToSlash(src), rel: filepath.ToSlash(rel), content: b})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("sdk: custom files: %w", err)
	}
	return out, nil
}

// libView is what the types and grpc outputs' files see.
type libView struct {
	Module, Title, Description, Version, GoVersion, Output, SPDX, Copyright string
	Deps                                                                    [][2]string
	Packages                                                                []libPackage
	// Stub is a stub constructor for the README: "shoppb.NewShelfServiceClient".
	Stub string
}

type libPackage struct{ Dir, Proto string }

// baseFiles are the repository files of the types and grpc outputs: go.mod,
// LICENSE and a README listing the packages.
func (g *gen) baseFiles() ([]genFile, error) {
	v := &libView{
		Module: g.module, Title: g.cfg.Title, Description: g.cfg.Description, Version: g.in.Version,
		GoVersion: g.goCfg.GoVersion, Output: g.goCfg.Output, SPDX: g.cfg.License.SPDX, Copyright: g.cfg.License.Copyright,
	}
	deps := map[string]string{
		"google.golang.org/protobuf": defaultDeps["google.golang.org/protobuf"],
		resourceNamesModule:          defaultDeps[resourceNamesModule],
	}
	if g.goCfg.Output != "types" {
		deps["google.golang.org/grpc"] = defaultDeps["google.golang.org/grpc"]
	}
	for k, val := range g.goCfg.Dependencies {
		deps[k] = val
	}
	for k, val := range deps {
		v.Deps = append(v.Deps, [2]string{k, val})
	}
	sort.Slice(v.Deps, func(i, j int) bool { return v.Deps[i][0] < v.Deps[j][0] })
	seen := map[string]bool{}
	for _, f := range g.api.Files {
		if !seen[f.Package] {
			seen[f.Package] = true
			v.Packages = append(v.Packages, libPackage{Dir: "pb/" + g.types.pbPkg[f.Package] + "pb", Proto: f.Package})
		}
	}
	sort.Slice(v.Packages, func(i, j int) bool { return v.Packages[i].Dir < v.Packages[j].Dir })
	if len(g.api.Services) > 0 {
		s := g.api.Services[0]
		v.Stub = g.types.pbPkg[s.Package] + "pb.New" + s.ProtoName + "Client"
	}
	var out []genFile
	for _, t := range []struct{ tmpl, path string }{{"repo/go.mod.tmpl", "go.mod"}, {"repo/README.lib.md.tmpl", "README.md"}} {
		b, err := g.renderText(t.tmpl, v)
		if err != nil {
			return nil, err
		}
		out = append(out, genFile{path: t.path, content: b})
	}
	lic, err := g.licenseText()
	if err != nil {
		return nil, err
	}
	return append(out, genFile{path: "LICENSE", content: lic}), nil
}
