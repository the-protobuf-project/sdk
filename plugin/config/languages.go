// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package config

// Languages holds each language's settings.
type Languages struct {
	Go         *Go         `yaml:"go" json:"go,omitempty"`
	TypeScript *TypeScript `yaml:"typescript" json:"typescript,omitempty"`
	Python     *Python     `yaml:"python" json:"python,omitempty"`
	Rust       *Rust       `yaml:"rust" json:"rust,omitempty"`
}

// The levels of languages.go.output.
const (
	OutputTypes = "types"
	OutputGRPC  = "grpc"
	OutputSDK   = "sdk"
)

// Go is the Go SDK's settings.
type Go struct {
	// Module path: "github.com/acme/acme-go".
	Module string `yaml:"module" json:"module"`
	// Package name of the root package; default the SDK name.
	Package string `yaml:"package" json:"package,omitempty"`
	// Repository on GitHub, "owner/name"; default from Module.
	Repository string `yaml:"repository" json:"repository,omitempty"`
	// Output is how much the backend generates, each level including the
	// one before: "types" (the pb/ message packages), "grpc" (plus their
	// gRPC client stubs: a plain gRPC client library, no GAPIC needed), or
	// "sdk" (plus GAPIC, the client, docs, examples, tests and CI). Default
	// "sdk".
	Output string `yaml:"output" json:"output,omitempty"`
	// GoVersion is go.mod's go line; default "1.26".
	GoVersion string `yaml:"go_version" json:"go_version,omitempty"`
	// GAPIC configures the protoc-gen-go_gapic subprocess.
	GAPIC GAPIC `yaml:"gapic" json:"gapic"`
	// Dependencies overrides go.mod's require versions by module path.
	Dependencies map[string]string `yaml:"dependencies" json:"dependencies,omitempty"`
	// CustomFiles is a directory, relative to sdk.yaml, copied verbatim into
	// the repository (helpers, hand-written examples). A custom file wins
	// over a generated one of the same path.
	CustomFiles string `yaml:"custom_files" json:"custom_files,omitempty"`
	// Examples writes examples/<service>/main.go skeletons; default true.
	Examples *bool `yaml:"examples" json:"examples,omitempty"`
	// Lint is the golangci-lint version CI runs; default "latest".
	Lint string `yaml:"lint" json:"lint,omitempty"`
}

// ExamplesEnabled reports whether example skeletons are written.
func (g *Go) ExamplesEnabled() bool { return g.Examples == nil || *g.Examples }

// GAPIC is the protoc-gen-go_gapic subprocess.
type GAPIC struct {
	// Plugin is the executable, on PATH or a path; default
	// "protoc-gen-go_gapic" (brew install the-protobuf-project/tap/protoc-gen-go-gapic).
	Plugin string `yaml:"plugin" json:"plugin,omitempty"`
	// Version the CI installs (go install ...gapic-generator-go/cmd/protoc-gen-go_gapic@v<Version>).
	Version string `yaml:"version" json:"version,omitempty"`
	// ServiceConfig is a gRPC service config JSON (retry policies), relative
	// to sdk.yaml, handed to GAPIC.
	ServiceConfig string `yaml:"service_config" json:"service_config,omitempty"`
}
