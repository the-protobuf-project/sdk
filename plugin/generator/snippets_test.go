// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator_test

// snippets_test.go checks that the code snippets of every generated
// README.md and docs page are formatted as each language's formatter
// writes them: gofmt (in process), ruff format, prettier and rustfmt (each
// skipped when not installed; $SDK_PRETTIER names a prettier command).

import (
	"bytes"
	"go/format"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// snippet is one fenced code block.
type snippet struct {
	lang, code string
	line       int
}

func snippets(md string) []snippet {
	var out []snippet
	lines := strings.Split(md, "\n")
	for i := 0; i < len(lines); i++ {
		fence := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(fence, "```") || fence == "```" {
			continue
		}
		s := snippet{lang: strings.TrimPrefix(fence, "```"), line: i + 1}
		var b strings.Builder
		for i++; i < len(lines) && strings.TrimSpace(lines[i]) != "```"; i++ {
			b.WriteString(lines[i] + "\n")
		}
		s.code = b.String()
		out = append(out, s)
	}
	return out
}

// formatters format one snippet of a language, or report it is not
// installed.
var formatters = map[string]func(t *testing.T, code string) (string, bool){
	"go": func(t *testing.T, code string) (string, bool) {
		b, err := format.Source([]byte(code))
		if err != nil {
			t.Errorf("gofmt: %v\n%s", err, code)
			return code, true
		}
		return string(b), true
	},
	"python": func(t *testing.T, code string) (string, bool) {
		return external(t, code, "ruff", "format", "--quiet", "--line-length", "88", "-")
	},
	"ts": func(t *testing.T, code string) (string, bool) {
		cmd := os.Getenv("SDK_PRETTIER")
		if cmd == "" {
			cmd = "prettier"
		}
		args := strings.Fields(cmd)
		return external(t, code, args[0], append(args[1:], "--parser", "typescript", "--single-quote", "--print-width", "100")...)
	},
	"rust": func(t *testing.T, code string) (string, bool) {
		return external(t, code, "rustfmt", "--edition", "2024", "--emit", "stdout", "--quiet")
	},
}

func external(t *testing.T, code, name string, args ...string) (string, bool) {
	t.Helper()
	path, err := exec.LookPath(name)
	if err != nil {
		return "", false
	}
	cmd := exec.Command(path, args...)
	cmd.Stdin = strings.NewReader(code)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		t.Errorf("%s: %v\n%s\n%s", name, err, errb.String(), code)
		return code, true
	}
	return out.String(), true
}

// maxWidth is each language's line length, comments included: the
// formatter's (ruff's 88, rustfmt's and the TypeScript backend's prettier
// 100), and 100 for Go, which gofmt leaves to the writer. A trailing
// comment does not count to prettier's width, so the check counts it.
var maxWidth = map[string]int{"go": 100, "python": 88, "ts": 100, "rust": 100}

// width is a line's columns, a tab counting four (gofmt's indentation).
func width(l string) int {
	return len([]rune(strings.ReplaceAll(l, "\t", "    ")))
}

func TestReadmeSnippetsFormatted(t *testing.T) {
	var docs []string
	for _, pattern := range []string{
		"../../testdata/cases/*/golden/go/README.md",
		"../../testdata/cases/*/golden/go/docs/*.md",
		"../../testdata/python/*/golden/python/README.md",
		"../../testdata/python/*/golden/python/docs/*.md",
		"../../testdata/typescript/*/golden/typescript/README.md",
		"../../testdata/typescript/*/golden/typescript/docs/*.md",
		"../../testdata/rust/*/golden/rust/README.md",
		"../../testdata/rust/*/golden/rust/docs/*.md",
		"../../README.md",
	} {
		m, _ := filepath.Glob(pattern)
		docs = append(docs, m...)
	}
	if len(docs) == 0 {
		t.Fatal("no golden docs")
	}
	missing := map[string]bool{}
	for _, doc := range docs {
		b, err := os.ReadFile(doc)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range snippets(string(b)) {
			f, ok := formatters[s.lang]
			if !ok {
				continue
			}
			for i, l := range strings.Split(strings.TrimRight(s.code, "\n"), "\n") {
				if w := width(l); w > maxWidth[s.lang] {
					t.Errorf("%s:%d: a %s line is %d columns, over %d; wrap it:\n%s", doc, s.line+1+i, s.lang, w, maxWidth[s.lang], l)
				}
			}
			got, installed := f(t, s.code)
			if !installed {
				missing[s.lang] = true
				continue
			}
			if got != s.code {
				t.Errorf("%s:%d: the %s snippet is not formatted; want:\n%s\ngot:\n%s", doc, s.line, s.lang, got, s.code)
			}
		}
	}
	for lang := range missing {
		t.Logf("%s snippets not checked: its formatter is not installed", lang)
	}
}
