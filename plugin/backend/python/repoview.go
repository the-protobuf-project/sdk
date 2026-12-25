// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package python

// repoView is what the repository templates see.
type repoView struct {
	*view
	Copyright, SPDX                 string
	Notice, Changelog, DocsResource bool
	ReadmeTitle, Intro, Footer      string
	Recipes                         []recipe
	Deps                            [][2]string
	DevDeps                         []string
	GAPICVersion, Plugin            string
	KilnVersion                     string
	Event, Schedule                 string
	Input                           string
	References                      []refView
	CustomDir                       string
	// HasExamples is whether the repository has examples/: generated ones
	// or custom files'.
	HasExamples            bool
	Examples               []*svcView
	ResourceMap            string
	Homepage, Organization string
	// ReadmeTypes are the types the README's snippets use.
	ReadmeTypes []string
	// The workflows' parts shared by every language (package pipeline).
	SandboxJob, SandboxDependabot, VersionJob, Triggers, NotesStep string
}

type recipe struct{ Title, Body string }

type refView struct{ Module, Image string }

// defaultDeps are pyproject.toml's runtime requirements: GAPIC Python's own,
// plus grpcio-status for the error details.
var defaultDeps = map[string]string{
	"google-api-core[grpc]":    ">=2.28.0,<3.0.0",
	"google-auth":              ">=2.14.1,<3.0.0,!=2.24.0,!=2.25.0",
	"googleapis-common-protos": ">=1.66.0,<2.0.0",
	"grpcio":                   ">=1.59.0,<2.0.0",
	"grpcio-status":            ">=1.59.0,<2.0.0",
	"proto-plus":               ">=1.26.1,<2.0.0",
	"protobuf":                 ">=6.33.5,<8.0.0",
}

var devDeps = []string{
	"mypy>=1.13",
	"pytest>=8.3",
	"pytest-asyncio>=0.24",
	"ruff>=0.8",
	"types-protobuf>=5.29",
}
