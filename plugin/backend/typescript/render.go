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
