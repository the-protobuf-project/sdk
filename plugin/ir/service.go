// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Service nodes of the client tree, with their traversal.

package ir

// Service is one node of the client: a top-level service (client.Shelves) or a
// nested resource collection within one (client.Shelves.Books).
type Service struct {
	// Name is the field name, PascalCase ("Shelves", "Books").
	Name string `json:"name"`
	// Key is the snake_case key that per-service options use ("shelves").
	// Nested nodes share their root's key.
	Key string `json:"key"`
	// TypeName is the facade type's name, PascalCase ("ShelfService",
	// "ShelfBookService"); backends may append or drop the suffix.
	TypeName string `json:"type_name"`
	// Path is the field path from the client: ["Shelves", "Books"].
	Path []string `json:"path"`

	// Proto is the proto service's full name. Nested nodes carry their
	// root's: they call the same service.
	Proto string `json:"proto"`
	// ProtoName is the service's simple name ("ShelfService").
	ProtoName string `json:"proto_name"`
	// Package is the proto package ("acme.shop.v1").
	Package string `json:"package"`
	// File is the proto file declaring the service.
	File string `json:"file"`
	// DefaultHost is google.api.default_host, if set.
	DefaultHost string `json:"default_host,omitempty"`

	// Resource is the type of the resource this node manages; empty for a
	// service whose methods are about no single resource.
	Resource string `json:"resource,omitempty"`

	// Doc is the proto comment (or sdk.yaml's doc).
	Doc string `json:"doc,omitempty"`
	// Deprecated is google.protobuf.ServiceOptions.deprecated.
	Deprecated bool `json:"deprecated,omitempty"`
	// Hidden services are not fields of the client; they are reachable
	// only through Nested.
	Hidden bool `json:"hidden,omitempty"`

	// Methods are this node's methods, in proto order.
	Methods []*Method `json:"methods"`
	// Children are nested resource collections, from the resource patterns:
	// a resource whose parent is this node's resource.
	Children []*Service `json:"children,omitempty"`
	// Nested names other top-level services (by Name) that are also fields
	// of this node, from sdk.yaml's nest.
	Nested []string `json:"nested,omitempty"`
}

// StubOnly reports a service no facade has anything of: every method
// excluded (a service that only streams, say), and no resource or nested
// service under it. Backends still generate its messages and gRPC stub,
// and give it no client field, facade type, docs, example or README
// section.
func (s *Service) StubOnly() bool {
	return len(s.Methods) == 0 && len(s.Children) == 0 && len(s.Nested) == 0
}

// Walk calls fn for every service node, depth first, roots in order.
func (a *API) Walk(fn func(*Service)) {
	var walk func(*Service)
	walk = func(s *Service) {
		fn(s)
		for _, c := range s.Children {
			walk(c)
		}
	}
	for _, s := range a.Services {
		walk(s)
	}
}
