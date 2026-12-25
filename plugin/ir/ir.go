// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package ir is the language-neutral model of an SDK: what every backend
// (Go, TypeScript, Python) generates from, built once from the protobuf
// descriptors and sdk.yaml by Build.
//
// The IR answers the questions an SDK generator has, so that no backend
// re-reads descriptors for them:
//
//   - Which services does the client have, under which names, and how are
//     their resources nested (client.Shelves.Books)?
//   - What is each method in AIP terms (Create, Get, List, custom Extend …),
//     what is its SDK verb (New, Get, List, Extend), does it page, which
//     request fields are REQUIRED, is its resource etag-guarded?
//   - Which messages and enums make up the API's types, and under which
//     collision-free SDK names?
//   - Which error reasons (google.rpc.ErrorInfo, AIP-193) can a call return?
//   - What do the proto comments say about each of them?
//
// Every cross-reference is by full proto name (a string), never a pointer, so
// the IR marshals to JSON as is: `protoc-gen-sdk lang=ir` writes it, and the
// golden tests compare it. API.Message, API.Enum, API.Resource and
// API.Service look references up.
package ir

import (
	"strconv"
)

// API is one SDK's model.
type API struct {
	// Name is the SDK's name from sdk.yaml ("acme").
	Name string `json:"name"`
	// Title is its human name.
	Title string `json:"title"`
	// Description is sdk.yaml's description.
	Description string `json:"description,omitempty"`

	// Client is the default connection.
	Client Client `json:"client"`

	// Services are the client's services in sdk.yaml order, each the root of
	// its resource tree. Hidden services are included (Hidden set).
	Services []*Service `json:"services"`

	// Resources are every resource type the selected services touch, by
	// resource type ("shop.acme.example/Book"), sorted.
	Resources []*Resource `json:"resources"`

	// Messages and Enums are the API's types: every message and enum
	// declared in a file that the selected services' requests and responses
	// reach, sorted by full name.
	// Types of google.* packages (well-known types, google.type,
	// google.rpc …) are not included: languages map them to their own
	// libraries. Nested types are listed too, with Path set.
	Messages []*Message `json:"messages"`
	Enums    []*Enum    `json:"enums"`

	// Files are the proto files the types come from, in dependency order.
	Files []*File `json:"files"`

	// Errors are the error domains the API declares, with their reasons.
	Errors []*ErrorDomain `json:"errors"`

	// Warnings are things Build noticed and worked around; generators print
	// them to stderr.
	Warnings []string `json:"warnings,omitempty"`

	messages  map[string]*Message
	enums     map[string]*Enum
	resources map[string]*Resource
	services  map[string]*Service
}

// Client is the default connection settings.
type Client struct {
	// Host and Port of the default endpoint; for a Unix socket, localhost
	// and 0, and Target is set.
	Host string `json:"host"`
	Port int    `json:"port"`
	// Target is the default endpoint when it is a Unix socket rather than
	// host:port: "unix:///run/api.sock" or "unix:api.sock", as gRPC names
	// them.
	Target string `json:"target,omitempty"`
	// TLS by default.
	TLS bool `json:"tls"`
	// EnvPrefix of the environment variables the client reads.
	EnvPrefix string `json:"env_prefix"`
	// Auth is "none", "bearer" or "api_key"; AuthHeader the metadata key that
	// carries the credential; AuthEnv the variable it is read from.
	Auth       string `json:"auth"`
	AuthHeader string `json:"auth_header,omitempty"`
	AuthEnv    string `json:"auth_env,omitempty"`
	// Metadata sent with every call.
	Metadata map[string]string `json:"metadata,omitempty"`
	// TimeoutSeconds is the default call timeout; 0 is none.
	TimeoutSeconds float64 `json:"timeout_seconds,omitempty"`
	// MaxRetries of a call failing with UNAVAILABLE.
	MaxRetries int `json:"max_retries"`
}

// Endpoint is the default endpoint as gRPC dials it: Target for a Unix
// socket, else host:port.
func (c Client) Endpoint() string {
	if c.Target != "" {
		return c.Target
	}
	return c.Host + ":" + strconv.Itoa(c.Port)
}

// Message looks up a message by full name.
func (a *API) Message(full string) *Message { return a.messages[full] }

// Enum looks up an enum by full name.
func (a *API) Enum(full string) *Enum { return a.enums[full] }

// Resource looks up a resource by type.
func (a *API) Resource(typ string) *Resource { return a.resources[typ] }

// Service looks up a top-level service by Name.
func (a *API) Service(name string) *Service { return a.services[name] }

// Index rebuilds the lookup maps; Build calls it, and a consumer that
// unmarshals an API from JSON must.
func (a *API) Index() {
	a.messages = map[string]*Message{}
	a.enums = map[string]*Enum{}
	a.resources = map[string]*Resource{}
	a.services = map[string]*Service{}
	for _, m := range a.Messages {
		a.messages[m.FullName] = m
	}
	for _, e := range a.Enums {
		a.enums[e.FullName] = e
	}
	for _, r := range a.Resources {
		a.resources[r.Type] = r
	}
	for _, s := range a.Services {
		a.services[s.Name] = s
	}
}
