// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

import (
	"github.com/the-protobuf-project/sdk/plugin/config"
)

// defaultDeps are go.mod's requirements; go mod tidy settles the rest.
var defaultDeps = map[string]string{
	"github.com/googleapis/gax-go/v2":           "v2.27.0",
	resourceNamesModule:                         "v0.0.0-20260616190751-3e187a5d3da5",
	"google.golang.org/api":                     "v0.308.0",
	"google.golang.org/genproto/googleapis/rpc": "v0.0.0-20261019180522-ce908d29299b",
	"google.golang.org/grpc":                    "v1.84.0",
	"google.golang.org/protobuf":                "v1.36.12",
}

// repoView is what the repository templates see.
type repoView struct {
	*sdkView
	Version        string
	Copyright      string
	SPDX           string
	Notice         bool
	Docs           docsView
	Recipes        []recipeView
	Deps           [][2]string
	GAPICVer       string
	Plugin         string
	KilnVersion    string
	Event          string
	Schedule       string
	Lint           string
	ProxyPath      string
	Changelog      bool
	Examples       []exampleView
	CustomExamples []string
	ReadmeTitle    string
	Intro          string
	Footer         string
	Input          string
	References     []config.Reference
	CustomDir      string
	HasModify      bool
	Layers         string
	ResourceMap    string
	Services       []*serviceDoc
	// The workflows' parts shared by every language (package pipeline).
	SandboxJob, SandboxDependabot, VersionJob, Triggers, NotesStep string
}

type docsView struct{ Resources bool }

type recipeView struct{ Title, Body string }

type exampleView struct {
	Dir, Svc, Field, Access string
	Kind                    string // "list", "get", "none"
	Method                  string
	Params                  string // Go type
	Flags                   []exampleFlag
	ItemHasName             bool
}

type exampleFlag struct{ Name, GoName, Help string }

// serviceDoc is one service node for README and docs/.
type serviceDoc struct {
	S       *svcView
	Diagram string
	Methods []*methodDoc
	Kids    []*serviceDoc
}

type methodDoc struct {
	M         *methodView
	Signature string
	Fields    []fieldDoc
	Result    string
	Snippet   string
}

type fieldDoc struct{ Name, GoName, Type, Required, Doc string }
