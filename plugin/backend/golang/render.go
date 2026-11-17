// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

// render.go executes the Go templates. A template writes its package clause
// and body; the imports are what it asked for through imp (a package by
// path) and typ (a protobuf type by full name), so no template lists imports
// it might not use, and none is ever renamed.

import (
	"bytes"
	"embed"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/template"

	"github.com/the-protobuf-project/sdk/plugin/ir"
)

//go:embed all:templates
var templateFS embed.FS

// fileImports collects one file's imports.
type fileImports struct {
	self  string // the file's own import path
	paths map[string]bool
	g     *gen
}

func (fi *fileImports) add(path string) {
	if path != "" && path != fi.self {
		fi.paths[path] = true
	}
}

// typ is the Go expression for the protobuf type full in this file:
// "Hold", "acme.Book" or "emptypb.Empty".
func (fi *fileImports) typ(full string) (string, error) {
	id, ok := fi.g.types.goName[full]
	if !ok {
		return "", fmt.Errorf("no Go type for %s", full)
	}
	if string(id.GoImportPath) == fi.self {
		return id.GoName, nil
	}
	fi.add(string(id.GoImportPath))
	return declaredName(string(id.GoImportPath), fi.g.types.pkgName) + "." + id.GoName, nil
}

// renderGo executes the named template for a file in package importPath.
func (g *gen) renderGo(name, importPath string, data any) ([]byte, error) {
	fi := &fileImports{self: importPath, paths: map[string]bool{}, g: g}
	t, err := g.templates(fi)
	if err != nil {
		return nil, err
	}
	var body bytes.Buffer
	if err := t.ExecuteTemplate(&body, name, data); err != nil {
		return nil, fmt.Errorf("sdk: go: template %s: %w", name, err)
	}
	src := body.Bytes()
	// Splice the imports in after the package clause.
	i := bytes.Index(src, []byte("\npackage "))
	if !bytes.HasPrefix(src, []byte("package ")) && i < 0 {
		return nil, fmt.Errorf("sdk: go: template %s wrote no package clause", name)
	}
	if bytes.HasPrefix(src, []byte("package ")) {
		i = 0
	} else {
		i++
	}
	end := bytes.IndexByte(src[i:], '\n') + i + 1
	var paths []string
	for p := range fi.paths {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var imp bytes.Buffer
	if len(paths) > 0 {
		imp.WriteString("\nimport (\n")
		for _, p := range paths {
			fmt.Fprintf(&imp, "\t%q\n", p)
		}
		imp.WriteString(")\n")
	}
	out := append(append(append([]byte{}, src[:end]...), imp.Bytes()...), src[end:]...)
	sorted, err := sortImports(out)
	if err != nil {
		debug := filepath.Join(os.TempDir(), "protoc-gen-sdk-"+strings.ReplaceAll(name, "/", "_"))
		_ = os.WriteFile(debug, out, 0o644)
		return nil, fmt.Errorf("sdk: go: template %s rendered invalid Go (written to %s): %w", name, debug, err)
	}
	return sorted, nil
}

// renderText executes a non-Go template.
func (g *gen) renderText(name string, data any) ([]byte, error) {
	t, err := g.templates(&fileImports{paths: map[string]bool{}, g: g})
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	if err := t.ExecuteTemplate(&b, name, data); err != nil {
		return nil, fmt.Errorf("sdk: go: template %s: %w", name, err)
	}
	if strings.HasSuffix(name, ".md.tmpl") {
		return formatSnippets(b.Bytes()), nil
	}
	return b.Bytes(), nil
}

// formatSnippets gofmts every go block of Markdown (files, declarations or
// statement lists), so the snippets read as gofmt writes code; a block
// gofmt cannot parse is left as it is.
func formatSnippets(md []byte) []byte {
	lines := strings.SplitAfter(string(md), "\n")
	var out strings.Builder
	for i := 0; i < len(lines); i++ {
		out.WriteString(lines[i])
		if strings.TrimSpace(lines[i]) != "```go" {
			continue
		}
		var block strings.Builder
		j := i + 1
		for ; j < len(lines) && strings.TrimSpace(lines[j]) != "```"; j++ {
			block.WriteString(lines[j])
		}
		if formatted, err := format.Source([]byte(block.String())); err == nil {
			out.Write(formatted)
		} else {
			out.WriteString(block.String())
		}
		i = j - 1
	}
	return []byte(out.String())
}

func (g *gen) templates(fi *fileImports) (*template.Template, error) {
	funcs := template.FuncMap{
		"imp": func(paths ...string) string {
			for _, p := range paths {
				fi.add(p)
			}
			return ""
		},
		"typ":           fi.typ,
		"comment":       goComment,
		"indent":        indent,
		"quote":         func(s string) string { return fmt.Sprintf("%q", s) },
		"backquote":     func(s string) string { return "`" + s + "`" },
		"join":          strings.Join,
		"lower":         strings.ToLower,
		"upper":         strings.ToUpper,
		"title":         ir.Pascal,
		"camel":         ir.Camel,
		"snake":         ir.Snake,
		"kebab":         ir.Kebab,
		"trim":          strings.TrimSpace,
		"hasPrefix":     strings.HasPrefix,
		"add":           func(a, b int) int { return a + b },
		"header":        g.licenseHeader,
		"banner":        g.banner,
		"version":       func() string { return g.in.Version },
		"mdDoc":         markdownDoc,
		"firstSentence": firstSentence,
		"list":          func(xs ...any) []any { return xs },
		"goName":        func(full string) string { n, _ := g.goName(full); return n },
	}
	t := template.New("").Funcs(funcs)
	// Templates are named by their path under templates/: types/ (protobuf
	// and gRPC), transport/ (connection and call configuration), client/
	// (the facade), repo/, ci/, examples/. YAML and shell templates use
	// [[ ]], as GitHub expressions and shell use {{ }} and ${{ }}.
	err := fs.WalkDir(templateFS, "templates", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := templateFS.ReadFile(p)
		if err != nil {
			return err
		}
		name := strings.TrimPrefix(p, "templates/")
		nt := t.New(name)
		if strings.HasSuffix(name, ".yaml.tmpl") || strings.HasSuffix(name, ".sh.tmpl") {
			nt = nt.Delims("[[", "]]")
		}
		if _, err := nt.Parse(string(b)); err != nil {
			return fmt.Errorf("sdk: go: template %s: %w", name, err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return t, nil
}

// goComment renders text as a // comment, every line prefixed; empty text
// renders nothing.
func goComment(prefix, text string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}
	var b strings.Builder
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimRight(l, " \t")
		if l == "" {
			b.WriteString(prefix + "//\n")
			continue
		}
		b.WriteString(prefix + "// " + l + "\n")
	}
	return b.String()
}

func indent(prefix, text string) string {
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		if l != "" {
			lines[i] = prefix + l
		}
	}
	return strings.Join(lines, "\n")
}

// markdownDoc is a proto comment fit for Markdown: unchanged but trimmed.
func markdownDoc(s string) string { return strings.TrimSpace(s) }

// firstSentence is a comment's first sentence (up to the first ". " or the
// first blank line), for tables.
func firstSentence(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "\n\n"); i >= 0 {
		s = s[:i]
	}
	s = strings.Join(strings.Fields(s), " ")
	if i := strings.Index(s, ". "); i >= 0 {
		s = s[:i+1]
	}
	return strings.ReplaceAll(s, "|", "\\|")
}
