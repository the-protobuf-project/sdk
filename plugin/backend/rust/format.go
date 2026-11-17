// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rust

// format.go runs rustfmt over what the backend writes: the crate, tests and
// examples, and every rust block of its Markdown (README.md, docs/), so
// the snippets read as cargo fmt writes code. librarian formats its own
// crates. Without rustfmt on PATH the output is the templates' own, which
// follow rustfmt's style closely but not in every line break.

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// rustfmtPath is rustfmt, or "" when it is not on PATH.
func rustfmtPath() string {
	p, err := exec.LookPath("rustfmt")
	if err != nil {
		return ""
	}
	return p
}

// rustfmt formats Rust source.
func rustfmt(bin string, src []byte) ([]byte, error) {
	cmd := exec.Command(bin, "--edition", "2024", "--emit", "stdout", "--quiet")
	cmd.Stdin = bytes.NewReader(src)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%v\n%s", err, errb.String())
	}
	return out.Bytes(), nil
}

// format formats the backend's Rust files and Markdown snippets in place.
func (g *gen) format(files []genFile) error {
	bin := rustfmtPath()
	if bin == "" {
		return nil
	}
	for i, f := range files {
		switch {
		case strings.HasPrefix(f.path, "gapic/"):
		case strings.HasSuffix(f.path, ".rs"):
			b, err := rustfmt(bin, f.content)
			if err != nil {
				return fmt.Errorf("sdk: rust: rustfmt %s: %w", f.path, err)
			}
			files[i].content = b
		case strings.HasSuffix(f.path, ".md"):
			b, err := formatSnippets(bin, f.content)
			if err != nil {
				return fmt.Errorf("sdk: rust: rustfmt a snippet of %s: %w", f.path, err)
			}
			files[i].content = b
		}
	}
	return nil
}

// formatSnippets formats every ```rust block of Markdown.
func formatSnippets(bin string, md []byte) ([]byte, error) {
	lines := strings.SplitAfter(string(md), "\n")
	var out strings.Builder
	for i := 0; i < len(lines); i++ {
		out.WriteString(lines[i])
		if strings.TrimSpace(lines[i]) != "```rust" {
			continue
		}
		var block strings.Builder
		j := i + 1
		for ; j < len(lines) && strings.TrimSpace(lines[j]) != "```"; j++ {
			block.WriteString(lines[j])
		}
		b, err := rustfmt(bin, []byte(block.String()))
		if err != nil {
			return nil, fmt.Errorf("%w\n%s", err, block.String())
		}
		out.Write(b)
		i = j - 1
	}
	return []byte(out.String()), nil
}
