// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

// render.go executes the templates. TypeScript, JavaScript and JSON
// templates use <% %> (TypeScript object literals nest braces), YAML and
// shell ones [[ ]] (GitHub expressions and shell use {{ }} and ${{ }}),
// Markdown ones {{ }}.

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/the-protobuf-project/sdk/plugin/ir"
	"github.com/the-protobuf-project/sdk/plugin/license"
)

//go:embed all:templates
var templateFS embed.FS

func (g *gen) render(name string, data any) ([]byte, error) {
	t, err := g.templates()
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	if err := t.ExecuteTemplate(&b, name, data); err != nil {
		return nil, fmt.Errorf("sdk: typescript: template %s: %w", name, err)
	}
	return collapseBlank(b.Bytes()), nil
}

// collapseBlank squeezes runs of blank lines (left by template actions) to
// one, and ends the file with one newline.
func collapseBlank(b []byte) []byte {
	lines := strings.Split(string(b), "\n")
	var out []string
	blank := 0
	for _, l := range lines {
		if strings.TrimSpace(l) == "" {
			blank++
			if blank > 1 {
				continue
			}
			out = append(out, "")
			continue
		}
		blank = 0
		out = append(out, strings.TrimRight(l, " \t"))
	}
	s := strings.TrimRight(strings.Join(out, "\n"), "\n") + "\n"
	return []byte(strings.TrimLeft(s, "\n"))
}

func (g *gen) templates() (*template.Template, error) {
	funcs := template.FuncMap{
		"doc":           jsDoc,
		"camel":         ir.Camel,
		"pascal":        ir.Pascal,
		"snake":         ir.Snake,
		"kebab":         ir.Kebab,
		"lower":         strings.ToLower,
		"upper":         strings.ToUpper,
		"trim":          strings.TrimSpace,
		"join":          strings.Join,
		"str":           tsString,
		"json":          func(v any) string { b, _ := json.Marshal(v); return string(b) },
		"jsonIndent":    func(v any) string { b, _ := json.MarshalIndent(v, "", "  "); return string(b) },
		"firstSentence": firstSentence,
		"mdDoc":         strings.TrimSpace,
		"rel":           relImport,
		"add":           func(a, b int) int { return a + b },
		"list":          func(xs ...any) []any { return xs },
		"hasPrefix":     strings.HasPrefix,
		"replace":       strings.ReplaceAll,
		"indent":        indent,
		"sample":        func(m *ir.Method) string { return sampleTS(g.api.Sample(m), 0) },
	}
	t := template.New("").Funcs(funcs)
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
		switch {
		case strings.HasSuffix(name, ".yaml.tmpl"), strings.HasSuffix(name, ".sh.tmpl"):
			nt = nt.Delims("[[", "]]")
		case strings.HasSuffix(name, ".md.tmpl"):
		default:
			nt = nt.Delims("<%", "%>")
		}
		if _, err := nt.Parse(string(b)); err != nil {
			return fmt.Errorf("sdk: typescript: template %s: %w", name, err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return t, nil
}

// jsDoc renders text as a JSDoc comment at indentation prefix, with extra
// lines (notes, tags) after a blank line; nothing when both are empty.
func jsDoc(prefix, text string, extra ...string) string {
	text = strings.TrimSpace(strings.ReplaceAll(text, "*/", "*\\/"))
	var lines []string
	if text != "" {
		lines = strings.Split(text, "\n")
	}
	var more []string
	for _, e := range extra {
		if e = strings.TrimSpace(e); e != "" {
			more = append(more, e)
		}
	}
	if len(more) > 0 {
		if len(lines) > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, more...)
	}
	if len(lines) == 0 {
		return ""
	}
	if len(lines) == 1 {
		return prefix + "/** " + lines[0] + " */\n"
	}
	var b strings.Builder
	b.WriteString(prefix + "/**\n")
	for _, l := range lines {
		l = strings.TrimRight(l, " \t")
		if l == "" {
			b.WriteString(prefix + " *\n")
			continue
		}
		b.WriteString(prefix + " * " + l + "\n")
	}
	b.WriteString(prefix + " */\n")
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

// firstSentence is a comment's first sentence, for tables.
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

// relImport is the relative module specifier of target (from src/, no
// extension) as seen from the module from.
func relImport(from, target string) string {
	r, err := filepath.Rel(filepath.Dir(from), target)
	if err != nil {
		return target
	}
	r = filepath.ToSlash(r)
	if !strings.HasPrefix(r, ".") {
		r = "./" + r
	}
	return r
}

// licenseHeader is the copyright and SPDX lines generated sources start
// with; empty when license.header is false.
func (g *gen) licenseHeader(prefix string) string {
	l := g.cfg.License
	if !l.HeaderEnabled() {
		return ""
	}
	var b strings.Builder
	if l.Copyright != "" {
		b.WriteString(prefix + " Copyright " + l.Copyright + "\n")
	}
	b.WriteString(prefix + " SPDX-License-Identifier: " + l.SPDX + "\n")
	return b.String()
}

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
			if d.Name() == ".git" || d.Name() == "node_modules" {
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
