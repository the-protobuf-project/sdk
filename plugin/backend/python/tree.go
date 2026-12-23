// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package python

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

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

// resourceDiagram is a Mermaid flowchart of the resources and the client
// attribute managing each.
func (g *gen) resourceDiagram() string {
	access := map[string]string{}
	for _, s := range g.v.All {
		if s.Node.Resource != "" {
			if _, ok := access[s.Node.Resource]; !ok {
				access[s.Node.Resource] = s.Access
			}
		}
	}
	id := func(t string) string {
		return strings.Map(func(r rune) rune {
			if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
				return r
			}
			return '_'
		}, t)
	}
	var b strings.Builder
	b.WriteString("flowchart TD\n")
	n := 0
	for _, r := range g.api.Resources {
		a, ok := access[r.Type]
		if !ok {
			continue
		}
		n++
		name := r.Type[strings.LastIndex(r.Type, "/")+1:]
		pat := ""
		if len(r.Patterns) > 0 {
			pat = "<br/><code>" + r.Patterns[0] + "</code>"
		}
		fmt.Fprintf(&b, "  %s[\"%s%s<br/>%s\"]\n", id(r.Type), name, pat, a)
	}
	for _, r := range g.api.Resources {
		if _, ok := access[r.Type]; !ok {
			continue
		}
		for _, p := range r.Parents {
			if _, ok := access[p]; ok {
				fmt.Fprintf(&b, "  %s --> %s\n", id(p), id(r.Type))
			}
		}
	}
	if n == 0 {
		return ""
	}
	return strings.TrimRight(b.String(), "\n")
}

type treeFile struct {
	src, rel string
	content  []byte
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
			if d.Name() == ".git" || d.Name() == "__pycache__" {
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

func containsSvc(xs []*svcView, x *svcView) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

// anchor is GitHub's heading anchor of a title.
func anchor(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		case r == ' ':
			b.WriteRune('-')
		}
	}
	return b.String()
}

// exampleMethod is the method an example of s calls: its first list method
// (the root's before its children's), else its first method with a result.
func exampleMethod(s *svcView) *methodView {
	var nodes []*svcView
	var walk func(n *svcView)
	walk = func(n *svcView) {
		nodes = append(nodes, n)
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(s)
	for _, n := range nodes {
		for _, m := range n.Methods {
			if m.Paged {
				return m
			}
		}
	}
	for _, n := range nodes {
		for _, m := range n.Methods {
			if m.Result != "" {
				return m
			}
		}
	}
	return nil
}
