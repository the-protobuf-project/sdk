// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator_test

// refusals_baseline_test.go runs every case of protoc-gen-sdk/testdata/_refusals
// in every mode that has an ERROR.txt in _baseline/_refusals/NAME/MODE (the
// text of the old plugin, which scripts/diff-baseline.sh holds the plugin to)
// and requires that error. The request is what protoc sends, built by kiln.

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/sdk/internal/testproto"
	"github.com/the-protobuf-project/sdk/plugin/generator"
)

const (
	refusalsDir = "../../protoc-gen-sdk/testdata/_refusals"
	baselineDir = "../../protoc-gen-sdk/testdata/_baseline/_refusals"
	acmeImports = "../../testdata/cases/acme/imports"
)

func TestRefusalsBaseline(t *testing.T) {
	dirs, err := os.ReadDir(baselineDir)
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no refusal baselines in %s: %v", baselineDir, err)
	}
	sem := make(chan struct{}, 4)
	for _, d := range dirs {
		t.Run(d.Name(), func(t *testing.T) {
			t.Parallel()
			sem <- struct{}{}
			defer func() { <-sem }()
			refusal(t, d.Name())
		})
	}
}

// refusal stages case name as the baseline did (<TMP>/stage/_refusals/NAME),
// and runs each of its modes.
func refusal(t *testing.T, name string) {
	root := t.TempDir()
	stage := filepath.Join(root, "stage", "_refusals", name)
	if err := os.CopyFS(stage, os.DirFS(filepath.Join(refusalsDir, name))); err != nil {
		t.Fatal(err)
	}
	imports := []string{filepath.Join(stage, "imports"), acmeImports}
	var refs []string
	mods, _ := os.ReadDir(filepath.Join(stage, "refs"))
	for _, m := range mods {
		img := filepath.Join(stage, "images", m.Name()+".binpb")
		testproto.Image(t, img, filepath.Join(stage, "refs", m.Name()), imports...)
		refs = append(refs, img)
	}
	req, refused := testproto.Refused(t, filepath.Join(stage, "proto"), imports, "")
	modes, _ := os.ReadDir(filepath.Join(baselineDir, name))
	for _, m := range modes {
		mode := m.Name()
		t.Run(mode, func(t *testing.T) {
			if testing.Short() && mode == "rust-gapic" {
				t.Skip("-short: librarian builds with cargo, minutes for some refusals") // as the integration tests
			}
			param := modeParam(t, stage, root, name, mode, strings.Join(refs, ":"))
			if req != nil {
				req.Parameter = &param
			}
			var err error
			if req == nil { // kiln refuses the graph; the plugin passes that on
				err = errors.New("<KILN> could not compile the request's files (exit status 1):\n" + strings.TrimRight(refused, "\n"))
			} else {
				_, err = generator.Generate(req, "test")
			}
			if err != nil && strings.Contains(err.Error(), "spurious network error") {
				t.Skip("cargo cannot reach crates.io")
			}
			if name == editionsCase {
				editionsNow(t, mode, err)
				return
			}
			if err == nil {
				t.Fatal("no error")
			}
			dir := filepath.Join(baselineDir, name, mode)
			n := -1
			if u, err := os.ReadFile(filepath.Join(dir, "UNSTABLE")); err == nil {
				first, _, _ := strings.Cut(string(u), "\n")
				n = atoi(first)
			}
			want := []string{filepath.Join(dir, "ERROR.txt")}
			if unordered[name] { // the error names one of two files, by map order
				want, _ = filepath.Glob(filepath.Join(baselineDir, name, "*", "ERROR.txt"))
			}
			var diffs []string
			for _, f := range want {
				b, _ := os.ReadFile(f)
				d := diffError("--sdk_out: "+err.Error(), string(b), root, n)
				if d == "" {
					return
				}
				diffs = append(diffs, d)
			}
			t.Errorf("error differs from the baseline\n%s", diffs[0])
		})
	}
}

// editionsCase was refused by protoc for the old plugin (its editions
// message); the plugin takes editions files now (docs/editions.md), so what
// is held is the new behaviour: a GAPIC program that cannot take an edition,
// and the TypeScript backend, refuse in their own words; the rest generate.
const editionsCase = "typescript-editions-file"

func editionsNow(t *testing.T, mode string, err error) {
	t.Helper()
	refused := strings.HasSuffix(mode, "-gapic") || strings.HasPrefix(mode, "typescript")
	switch {
	case refused && (err == nil || !strings.Contains(err.Error(), "edition")):
		t.Errorf("err = %v, want an editions refusal", err)
	case !refused && err != nil:
		t.Errorf("err = %v, want none", err)
	}
}

// unordered are the cases whose error names one of two files, chosen by map
// order: the baseline has either, in different modes.
var unordered = map[string]bool{"ir-descriptors-conflict": true, "ir-protokit-descriptors": true}
