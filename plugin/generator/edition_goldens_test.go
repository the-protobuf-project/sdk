// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator_test

// edition_goldens_test.go holds the edition cases' golden trees that kiln
// plugin test does not read. protoc-gen-sdk/testdata/_cases/edition-20NN/golden has
// five trees (README.md there): ir is the link target of edition-20NN-ir,
// and go-off is edition-20NN-go/golden, both read by kiln plugin test (their
// header says dev, those here say 0.3.0, the version that wrote them). The
// others are read here: python-off, rust-off (rustfmt formats it, as in
// TestRustGolden) and typescript-off (ERROR.txt: the backend refuses).

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/sdk/internal/testproto"
	"github.com/the-protobuf-project/sdk/plugin/generator"
)

// editionGolden generates the case's lang with gapic=off, as the version
// that wrote the trees (0.3.0) would.
func editionGolden(t *testing.T, dir, lang string) error {
	t.Helper()
	src := filepath.Join("..", "..", "protoc-gen-sdk", "testdata", "_cases", filepath.Base(dir))
	cfg := filepath.Join(src, "sdk.yaml")
	req := testproto.Request(t, filepath.Join(src, "proto"), nil, "lang="+lang+",gapic=off,config="+cfg)
	files, err := generator.Generate(req, "0.3.0")
	if err != nil {
		return err
	}
	if lang != "typescript" {
		compare(t, filepath.Join(dir, "golden", lang+"-off"), files)
	}
	return nil
}

func TestEditionGoldens(t *testing.T) {
	for _, name := range []string{"edition-2023", "edition-2024"} {
		dir := editionCase(name)
		for _, lang := range []string{"python", "rust"} {
			t.Run(name+"/"+lang, func(t *testing.T) {
				if lang == "rust" {
					rustCases(t) // skips without rustfmt
				}
				if err := editionGolden(t, dir, lang); err != nil {
					t.Fatal(err)
				}
			})
		}
		t.Run(name+"/typescript", func(t *testing.T) {
			err := editionGolden(t, dir, "typescript")
			if err == nil {
				t.Fatal("no error")
			}
			want, rerr := os.ReadFile(filepath.Join(dir, "golden", "typescript-off", "ERROR.txt"))
			if rerr != nil {
				t.Fatal(rerr)
			}
			// protoc prefixes the error with the option's name, and ends the line.
			if got := "--sdk_out: " + err.Error() + "\n"; got != string(want) {
				t.Errorf("error = %q, want %q", got, want)
			}
		})
	}
}

const (
	gateTail  = ". Declare the file in proto2 or proto3, or do not generate this language for this API"
	notesFile = "sdk: editions: acme/notes/v1/notes.proto is in "
)

// TestEditionsWithGAPIC: with GAPIC on, the SDK refuses an editions file
// before it looks for a GAPIC program (PATH is empty), and the error is
// exactly this text. TypeScript takes edition 2023, so there the backend's
// own refusal comes (as with gapic=off); edition 2024 is the gate's.
func TestEditionsWithGAPIC(t *testing.T) {
	ts := "sdk: typescript: acme.notes.v1.CreateNoteRequest is declared in acme/notes/v1/notes.proto, an editions file; " +
		"the TypeScript backend supports proto2 and proto3 files only"
	goWhy := "it declares no editions support and writes a client that does not compile against the messages of an edition file with explicit presence"
	pyWhy := "it declares no editions support and rebuilds the messages as proto3, which loses their presence, encoding and required fields"
	rsWhy := "it stops with \"unknown syntax: editions\" in prost-build"
	tsWhy := "it declares the editions from proto2 to 2023"
	for _, ed := range []string{"2023", "2024"} {
		want := map[string]string{
			"go":         notesFile + "edition " + ed + ", which protoc-gen-go_gapic 0.65.0 does not take: " + goWhy + gateTail,
			"python":     notesFile + "edition " + ed + ", which protoc-gen-python_gapic 1.43.1 does not take: " + pyWhy + gateTail,
			"rust":       notesFile + "edition " + ed + ", which librarian 0.53.0 does not take: " + rsWhy + gateTail,
			"typescript": ts,
		}
		if ed == "2024" {
			want["typescript"] = notesFile + "edition 2024, which protoc-gen-typescript_gapic 5.3.0 does not take: " + tsWhy +
				". Declare the file in proto2, proto3 or edition 2023, or do not generate this language for this API"
		}
		for lang, text := range want {
			t.Run("edition-"+ed+"/"+lang, func(t *testing.T) {
				t.Setenv("PATH", t.TempDir())
				_, err := run(t, editionCase("edition-"+ed), lang)
				if err == nil || strings.TrimSpace(err.Error()) != text {
					t.Errorf("err = %v\nwant   %s", err, text)
				}
			})
		}
	}
}
