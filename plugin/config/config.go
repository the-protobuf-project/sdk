// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package config reads sdk.yaml, the one file that says what an SDK is: its
// name, which services the client serves and under which names, how the
// client connects and authenticates, how name collisions between proto
// packages are resolved, the README and docs settings, the license, the
// publish targets, and each language's package and options.
//
// It is the protoc-gen-sdk analog of Stainless's stainless.yml. The JSON
// Schema at schema/sdk.schema.json describes the same shape for editors.
package config

// SDK is a parsed sdk.yaml.
type SDK struct {
	// Version of the file format; 1.
	Version int `yaml:"version" json:"version"`
	// Name is the SDK's name: the Go package, the client's name in docs, the
	// default of every language's package name ("acme").
	Name string `yaml:"name" json:"name"`
	// Title is the human name in READMEs ("acme").
	Title string `yaml:"title" json:"title,omitempty"`
	// Description is one or two sentences for the README and package docs.
	Description string `yaml:"description" json:"description,omitempty"`
	// Organization owns the generated repositories ("shokki-engineering").
	Organization string `yaml:"organization" json:"organization,omitempty"`
	// Homepage is the API's home page, linked from READMEs.
	Homepage string `yaml:"homepage" json:"homepage,omitempty"`

	License   License             `yaml:"license" json:"license"`
	Client    Client              `yaml:"client" json:"client"`
	Source    Source              `yaml:"source" json:"source"`
	Services  []Service           `yaml:"services" json:"services"`
	Resources map[string]Resource `yaml:"resources" json:"resources,omitempty"`
	Methods   map[string]Method   `yaml:"methods" json:"methods,omitempty"`
	Naming    Naming              `yaml:"naming" json:"naming"`
	Errors    Errors              `yaml:"errors" json:"errors"`
	Docs      Docs                `yaml:"docs" json:"docs"`
	Publish   Publish             `yaml:"publish" json:"publish"`
	Languages Languages           `yaml:"languages" json:"languages"`

	// Dir is the directory sdk.yaml was read from; relative paths in it
	// (custom files) resolve against it. Not part of the file.
	Dir string `yaml:"-" json:"-"`
	// Raw is the file's bytes, copied into each generated repository so it
	// can regenerate itself. Not part of the file.
	Raw []byte `yaml:"-" json:"-"`
}

// License is the generated repositories' license.
type License struct {
	// SPDX identifier: Apache-2.0, MIT, BSD-3-Clause, or another; the first
	// three have their full text built in, others need File.
	SPDX string `yaml:"spdx" json:"spdx"`
	// Copyright line holder and year: "2026 Shokki Engineering".
	Copyright string `yaml:"copyright" json:"copyright,omitempty"`
	// File is a license text to use instead of the built-in one, relative
	// to sdk.yaml.
	File string `yaml:"file" json:"file,omitempty"`
	// Notice writes a NOTICE file (Apache-2.0 convention).
	Notice bool `yaml:"notice" json:"notice,omitempty"`
	// Header puts "Copyright ... / SPDX-License-Identifier: ..." at the top
	// of every generated source file.
	Header *bool `yaml:"header" json:"header,omitempty"`
}

// HeaderEnabled reports whether source files get the license header.
func (l License) HeaderEnabled() bool { return l.Header == nil || *l.Header }
