// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package config

// Source is what the API comes from, so the generated repository can
// regenerate itself: its api/buf.gen.yaml generates Input, with every
// reference image built first.
type Source struct {
	// Input is the buf input the API is generated from: a BSR module with
	// its commit or label ("buf.build/acme/shop:v1.2.0"),
	// or a git or directory input buf accepts.
	Input string `yaml:"input" json:"input,omitempty"`
	// References are other modules whose services the SDK also covers (the
	// a shared module's services). buf runs a plugin once per input, so
	// they come in as descriptor-set images that the generator merges into
	// the request: `buf build <module> -o <image>`. Their selected services are
	// generated like the input's.
	References []Reference `yaml:"references" json:"references,omitempty"`
	// Plugin is what the regenerate workflow go-installs, package@version.
	// Default github.com/the-protobuf-project/sdk/plugin/cmd/protoc-gen-sdk
	// at this generator's version (latest for a dev build).
	Plugin string `yaml:"plugin" json:"plugin,omitempty"`
}

// Reference is one reference image.
type Reference struct {
	// Module is the BSR module, with commit or label, the image is built
	// from.
	Module string `yaml:"module" json:"module"`
	// Image is the image's path, relative to sdk.yaml.
	Image string `yaml:"image" json:"image"`
}

// Service selects one proto service for the client.
type Service struct {
	// Proto is the service's full name: "acme.shop.v1.ShelfService".
	Proto string `yaml:"proto" json:"proto"`
	// Name is the client field (PascalCase): "Shelves". Default: the plural of
	// the service's primary resource, else the service name without
	// "Service".
	Name string `yaml:"name" json:"name,omitempty"`
	// Key is the service's name in option.WithService and config: "shelves".
	// Default: Name in snake_case.
	Key string `yaml:"key" json:"key,omitempty"`
	// Type is the facade type's name ("ShelfService"). Default: Name
	// singularized + "Service".
	Type string `yaml:"type" json:"type,omitempty"`
	// Nest lists other selected services (by Name) also reachable as fields
	// of this one: Sites with nest [Resources] gives client.Sites.Resources.
	Nest []string `yaml:"nest" json:"nest,omitempty"`
	// Hidden keeps the service off the client's top level; it stays
	// reachable through the services that nest it.
	Hidden bool `yaml:"hidden" json:"hidden,omitempty"`
	// Doc replaces the service's proto comment in generated docs.
	Doc string `yaml:"doc" json:"doc,omitempty"`
	// Endpoint is this service's default endpoint when it differs from the
	// client's.
	Endpoint string `yaml:"endpoint" json:"endpoint,omitempty"`
}

// Resource overrides the naming of one resource type.
type Resource struct {
	// Singular, lowerCamel: "site".
	Singular string `yaml:"singular" json:"singular,omitempty"`
	// Plural, lowerCamel: "sites".
	Plural string `yaml:"plural" json:"plural,omitempty"`
}

// Method overrides one method, keyed by its full name
// ("acme.shop.v1.ShelfService.CreateBook").
type Method struct {
	// Name is the SDK verb ("New").
	Name string `yaml:"name" json:"name,omitempty"`
	// Exclude leaves the method out of the SDK.
	Exclude bool `yaml:"exclude" json:"exclude,omitempty"`
}
