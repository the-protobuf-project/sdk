// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Resources and the proto files the API's types come from.

package ir

// Resource is one resource type (AIP-123).
type Resource struct {
	// Type is the resource type: "shop.acme.example/Book".
	Type string `json:"type"`
	// Patterns are its name patterns.
	Patterns []string `json:"patterns"`
	// Singular and Plural are lowerCamel ("book", "books"), from the
	// descriptor, sdk.yaml, or derived from the type.
	Singular string `json:"singular"`
	Plural   string `json:"plural"`
	// Message is the message full name that is the resource.
	Message string `json:"message,omitempty"`
	// Parents are the resource types of the patterns' parents.
	Parents []string `json:"parents,omitempty"`
	// EtagField is the resource's etag field (AIP-154), if it has one.
	EtagField string `json:"etag_field,omitempty"`
	// NameField is the field holding the name; "name" by default.
	NameField string `json:"name_field,omitempty"`
}

// File is one proto file whose types are part of the API.
type File struct {
	// Path is the import path ("acme/shop/v1/shop.proto").
	Path string `json:"path"`
	// Package is the proto package.
	Package string `json:"package"`
	// Dependencies are the files it imports that are part of the API.
	Dependencies []string `json:"dependencies,omitempty"`
}
