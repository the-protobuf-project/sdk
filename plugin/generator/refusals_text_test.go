// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator_test

// refusals_text_test.go: the parameter of a mode and the text of an error, for
// refusals_baseline_test.go.

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"
)

var gapicProgram = map[string]string{"go": "protoc-gen-go_gapic", "python": "protoc-gen-python_gapic", "typescript": "protoc-gen-typescript_gapic", "rust": "librarian"}

// modeParam is the plugin parameter of mode: a GAPIC mode runs the program
// through a stand-in in <TMP>/shims, as scripts/diff-baseline.sh does, and
// skips when the program is not installed.
func modeParam(t *testing.T, stage, root, name, mode, refs string) string {
	if mode == "params" {
		b, err := os.ReadFile(filepath.Join(stage, "params"))
		if err != nil {
			t.Fatal(err)
		}
		p := strings.ReplaceAll(strings.TrimSpace(string(b)), "{CONFIG}", filepath.Join(stage, "sdk.yaml"))
		return strings.ReplaceAll(p, "{REFS}", refs)
	}
	lang, kind, _ := strings.Cut(mode, "-")
	p := "lang=" + lang
	switch kind {
	case "off":
		p += ",gapic=off"
	case "gapic":
		prog := gapicProgram[lang]
		real, err := exec.LookPath(prog)
		if err != nil {
			t.Skipf("%s is not installed", prog)
		}
		shim := filepath.Join(root, "shims", "_refusals", name, mode, prog)
		if err := os.MkdirAll(filepath.Dir(shim), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(shim, []byte("#!/bin/sh\nexec "+real+" \"$@\"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		p += ",gapic=" + shim
	}
	p += ",config=" + filepath.Join(stage, "sdk.yaml")
	if refs != "" {
		p += ",references=" + refs
	}
	return p
}

var (
	tmpDir  = regexp.MustCompile("(/private)?/var/folders/[^/]+/[^/]+/T/")
	rustTmp = regexp.MustCompile("protoc-gen-sdk-rust-[A-Za-z0-9]+")
	machine = regexp.MustCompile("<(PREFIX|TMPDIR)>")
)

// diffError is "" when the error is the baseline's text as the compare
// reads it: the paths of the run are <TMP>, <KILN> and <TMPDIR>, and "proto:"
// with a no-break space is "proto:" with a space. From the first line that
// names the tool prefix of the machine (a traceback, cargo's log), or after
// the first n lines (UNSTABLE), nothing is compared.
func diffError(got, want, root string, n int) string {
	kiln, _ := plugin.FindKiln()
	for _, p := range []string{root, strings.TrimPrefix(root, "/private")} {
		got = strings.ReplaceAll(got, p, "<TMP>")
	}
	got = strings.ReplaceAll(got, kiln, "<KILN>")
	got = rustTmp.ReplaceAllString(tmpDir.ReplaceAllString(got, "<TMPDIR>/"), "protoc-gen-sdk-rust-XXXX")
	fold := func(s string) []string {
		return strings.Split(strings.TrimRight(strings.ReplaceAll(s, "proto:\xc2\xa0", "proto: "), "\n"), "\n")
	}
	g, w := fold(got), fold(want)
	for i, l := range w {
		if machine.MatchString(l) || i == n {
			w, g = w[:i], g[:min(i, len(g))]
			break
		}
	}
	if strings.Join(g, "\n") == strings.Join(w, "\n") {
		return ""
	}
	return " got: " + strings.Join(g, "\n") + "\nwant: " + strings.Join(w, "\n")
}

func atoi(s string) int {
	n := 0
	for _, c := range strings.TrimSpace(s) {
		n = n*10 + int(c-'0')
	}
	return n
}
