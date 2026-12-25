// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator

// editions.go is the SDK's "editions" refusal: the plugin takes proto2 through
// edition 2024, but the GAPIC program of a language may not, and the SDK
// says so before it runs one. docs/editions.md has the table and how each
// limit was observed.

import (
	"fmt"
	"strings"

	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/sdk/plugin/config"
)

// gapicLimit is the newest edition a language's GAPIC generator takes.
type gapicLimit struct {
	// Program is the generator's name, as the error names it.
	Program string
	// Newest is the last edition it takes: EDITION_PROTO3 means proto2 and
	// proto3 files only.
	Newest descriptorpb.Edition
	// Why says what it does with a file of a later edition.
	Why string
}

// gapicLimits holds what was observed of the pinned versions (docs/editions.md).
// A language not in it is not limited.
var gapicLimits = map[string]gapicLimit{
	"go": {"protoc-gen-go_gapic", descriptorpb.Edition_EDITION_PROTO3,
		"it declares no editions support and writes a client that does not compile against the messages of an edition file with explicit presence"},
	"python": {"protoc-gen-python_gapic", descriptorpb.Edition_EDITION_PROTO3,
		"it declares no editions support and rebuilds the messages as proto3, which loses their presence, encoding and required fields"},
	"typescript": {"protoc-gen-typescript_gapic", descriptorpb.Edition_EDITION_2023,
		"it declares the editions from proto2 to 2023"},
	"rust": {"librarian", descriptorpb.Edition_EDITION_PROTO3,
		"it stops with \"unknown syntax: editions\" in prost-build"},
}

// checkEditions refuses a file to generate whose edition the GAPIC program of
// lang does not take, before the program runs. It does nothing when GAPIC is
// off.
func checkEditions(g *plugin.Gen, cfg *config.SDK, lang string, files []string, gapic string) error {
	lim, ok := gapicLimits[lang]
	if !ok || gapic == "off" {
		return nil
	}
	for _, f := range files {
		ed := g.Edition(f)
		if ed <= lim.Newest {
			continue
		}
		v, _ := cfg.GAPICVersion(lang)
		return fmt.Errorf("sdk: editions: %s is in %s, which %s %s does not take: %s. "+
			"Declare the file in %s, or do not generate this language for this API",
			f, editionName(ed), lim.Program, v, lim.Why, upTo(lim.Newest))
	}
	return nil
}

// editionName is "edition 2023", or "proto3".
func editionName(e descriptorpb.Edition) string {
	return strings.ToLower(strings.NewReplacer("EDITION_PROTO", "proto", "EDITION_", "edition ").Replace(e.String()))
}

// upTo says which syntaxes a limit allows.
func upTo(e descriptorpb.Edition) string {
	if e == descriptorpb.Edition_EDITION_PROTO3 {
		return "proto2 or proto3"
	}
	return "proto2, proto3 or " + editionName(e)
}
