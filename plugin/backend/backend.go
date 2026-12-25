// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package backend is the contract between the language-neutral IR and a
// language: a Backend turns an ir.API (plus the raw request, for engines
// such as GAPIC and protoc-gen-go that work on descriptors) into the files of
// one complete repository.
package backend

import (
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/sdk/plugin/config"
	"github.com/the-protobuf-project/sdk/plugin/ir"
)

// File is one generated file, its path relative to the output directory.
type File struct {
	Path    string
	Content []byte
}

// Input is what a backend generates from.
type Input struct {
	// API is the model.
	API *ir.API
	// Config is sdk.yaml.
	Config *config.SDK
	// Request is the CodeGeneratorRequest the plugin received.
	Request *pluginpb.CodeGeneratorRequest
	// Gen is the Gen the IR was built from: kiln's API graph and facts for
	// Request. A backend reads from it what a descriptor does not say, such
	// as the resolved features of a field.
	Gen *plugin.Gen
	// Version is protoc-gen-sdk's version, stamped into generated files:
	// the release version, or "dev".
	Version string
	// Params are the plugin parameters not consumed by the plugin itself
	// (backend-specific, such as gapic=<path>).
	Params map[string]string
}

// Backend generates one language.
type Backend interface {
	// Name is the lang= value: "go", "typescript", "python".
	Name() string
	// Reserved are the names the backend declares in the namespace the API's
	// types share (Go: the root package), so Build refuses types or
	// services that would collide with them.
	Reserved(cfg *config.SDK) []string
	// Flatten reports whether the backend puts every proto package's types
	// in one namespace (see ir.Options.Flatten).
	Flatten() bool
	// Generate renders the repository.
	Generate(in *Input) ([]File, error)
}
