// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"
)

func editionCase(name string) string {
	return filepath.Join("..", "..", "protoc-gen-sdk", "testdata", "_cases", name)
}

// TestEditionsRefusedBeforeGAPIC: a GAPIC program that cannot take an
// edition is not run ; the error names the file, the edition, the program and its
// version, and says what to do.
func TestEditionsRefusedBeforeGAPIC(t *testing.T) {
	tests := []struct{ dir, lang, edition, program string }{
		{"edition-2023", "go", "edition 2023", "protoc-gen-go_gapic 0.65.0"},
		{"edition-2023", "python", "edition 2023", "protoc-gen-python_gapic 1.43.1"},
		{"edition-2023", "rust", "edition 2023", "librarian 0.53.0"},
		{"edition-2024", "go", "edition 2024", "protoc-gen-go_gapic 0.65.0"},
		{"edition-2024", "python", "edition 2024", "protoc-gen-python_gapic 1.43.1"},
		{"edition-2024", "rust", "edition 2024", "librarian 0.53.0"},
	}
	for _, tt := range tests {
		t.Run(tt.dir+"/"+tt.lang, func(t *testing.T) {
			// GAPIC is not off, and its program is not on PATH: the refusal
			// comes first, or the error would be a missing program.
			kiln, err := plugin.FindKiln()
			if err != nil {
				t.Fatal(err)
			}
			t.Setenv("KILN", kiln)
			t.Setenv("PATH", t.TempDir())
			_, err = run(t, editionCase(tt.dir), tt.lang)
			if err == nil {
				t.Fatal("no error")
			}
			for _, want := range []string{"acme/notes/v1/notes.proto", tt.edition, tt.program, "Declare the file in"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("err = %v, want it to hold %q", err, want)
				}
			}
		})
	}
}

// TestTypeScriptEditionsRefusedBeforeGAPIC: the GAPIC program of TypeScript
// takes edition 2023, but the backend does not; its refusal names the type
// and the file, and comes before the program is looked for or run.
func TestTypeScriptEditionsRefusedBeforeGAPIC(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	_, err := run(t, editionCase("edition-2023"), "typescript")
	if err == nil {
		t.Fatal("no error")
	}
	for _, want := range []string{"sdk: typescript: acme.notes.v1.", "acme/notes/v1/notes.proto, an editions file"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("err = %v, want it to hold %q", err, want)
		}
	}
	if strings.Contains(err.Error(), "not found") {
		t.Errorf("err = %v: the program was looked for first", err)
	}
}

// TestEditionsWithoutGAPIC: with GAPIC off the editions files generate (the
// TypeScript backend refuses them in its own words).
func TestEditionsWithoutGAPIC(t *testing.T) {
	for _, dir := range []string{"edition-2023", "edition-2024"} {
		for _, lang := range []string{"ir", "go", "python", "rust"} {
			if _, err := run(t, editionCase(dir), lang, "gapic=off"); err != nil {
				t.Errorf("%s lang=%s: %v", dir, lang, err)
			}
		}
		_, err := run(t, editionCase(dir), "typescript", "gapic=off")
		if err == nil || !strings.Contains(err.Error(), "an editions file") {
			t.Errorf("%s lang=typescript: err = %v, want the editions refusal", dir, err)
		}
	}
}
