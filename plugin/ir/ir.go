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

// Kind is a method's AIP kind.
type Kind string

// The method kinds.
const (
	KindCreate      Kind = "create"       // AIP-133
	KindGet         Kind = "get"          // AIP-131
	KindList        Kind = "list"         // AIP-132
	KindUpdate      Kind = "update"       // AIP-134
	KindDelete      Kind = "delete"       // AIP-135
	KindUndelete    Kind = "undelete"     // AIP-164
	KindBatchGet    Kind = "batch_get"    // AIP-231
	KindBatchCreate Kind = "batch_create" // AIP-233
	KindBatchUpdate Kind = "batch_update" // AIP-234
	KindBatchDelete Kind = "batch_delete" // AIP-235
	// KindCustom is AIP-136: a verb on a resource (":extend") or a
	// collection.
	KindCustom Kind = "custom"
	// KindService is a method about no resource of the service
	// (ComputeAvailability).
	KindService Kind = "service"
)

// Streaming says which side of a call streams.
type Streaming string

// The streaming shapes.
const (
	Unary           Streaming = ""
	ServerStreaming Streaming = "server"
	ClientStreaming Streaming = "client"
	BidiStreaming   Streaming = "bidi"
)

// Method is one RPC.
type Method struct {
	// Name is the SDK verb, PascalCase: "New", "Get", "List", "Extend",
	// "ComputeAvailability".
	Name string `json:"name"`
	// RPC is the proto method's name ("CreateShelf"); FullName its full name
	// ("acme.shop.v1.ShelfService.CreateBook"); GRPCPath the wire
	// path ("/acme.shop.v1.ShelfService/CreateBook").
	RPC      string `json:"rpc"`
	FullName string `json:"full_name"`
	GRPCPath string `json:"grpc_path"`
	// Kind is the AIP kind.
	Kind Kind `json:"kind"`
	// Verb is the custom verb as the HTTP binding spells it ("extend"), for
	// custom methods.
	Verb string `json:"verb,omitempty"`

	// Input is the request message; Output the response message, or empty
	// when it is google.protobuf.Empty (the SDK returns nothing).
	Input  string `json:"input"`
	Output string `json:"output,omitempty"`
	// OutputType is the response's full name even when it is Empty.
	OutputType string `json:"output_type"`
	// Resource is the resource type the method acts on, if any.
	Resource string `json:"resource,omitempty"`

	// Fields of the request with a role: the resource name, the parent, the
	// resource body, the client-chosen id, the update mask, the etag.
	NameField       string `json:"name_field,omitempty"`
	ParentField     string `json:"parent_field,omitempty"`
	ResourceField   string `json:"resource_field,omitempty"`
	IDField         string `json:"id_field,omitempty"`
	UpdateMaskField string `json:"update_mask_field,omitempty"`
	EtagField       string `json:"etag_field,omitempty"`

	// Required are the request's REQUIRED fields (google.api.field_behavior),
	// by proto name, in field order.
	Required []string `json:"required,omitempty"`

	// Pagination is set when the method pages (AIP-158).
	Pagination *Pagination `json:"pagination,omitempty"`
	// Streaming is the streaming shape; LRO marks a google.longrunning
	// method. Backends may refuse either.
	Streaming Streaming `json:"streaming,omitempty"`
	LRO       bool      `json:"lro,omitempty"`

	// HTTP is the primary google.api.http binding, if any, and
	// AdditionalHTTP its additional_bindings: what a REST or fallback
	// transport (GAPIC fallback in browsers) sends.
	HTTP           *HTTPRule   `json:"http,omitempty"`
	AdditionalHTTP []*HTTPRule `json:"additional_http,omitempty"`
	// Signatures are google.api.method_signature: flattened argument lists.
	Signatures [][]string `json:"signatures,omitempty"`

	// Doc is the proto comment; Deprecated the method option.
	Doc        string `json:"doc,omitempty"`
	Deprecated bool   `json:"deprecated,omitempty"`
}

// Pagination describes a paged method (AIP-158).
type Pagination struct {
	// PageSizeField and PageTokenField are request fields; NextPageTokenField
	// and ItemsField response fields.
	PageSizeField      string `json:"page_size_field"`
	PageTokenField     string `json:"page_token_field"`
	NextPageTokenField string `json:"next_page_token_field"`
	ItemsField         string `json:"items_field"`
	// ItemType is the items' message full name, or the scalar kind
	// ("string") for a repeated scalar.
	ItemType string `json:"item_type"`
	// ItemIsMessage is false for repeated scalars.
	ItemIsMessage bool `json:"item_is_message"`
}

// HTTPRule is a method's REST binding (AIP-127), as protokit's service IR
// reads it.
type HTTPRule struct {
	// Method is GET, POST, PATCH, PUT, DELETE or a custom token.
	Method string `json:"method"`
	// Path is the path template as declared: "/v1/{name=shelves/*}:lend".
	Path string `json:"path"`
	// Body is "*" (the whole request), a field path, or empty (no body).
	Body string `json:"body,omitempty"`
	// Verb is the AIP-136 custom verb without its colon.
	Verb string `json:"verb,omitempty"`
	// PathParams are the request field paths the template captures.
	PathParams []string `json:"path_params,omitempty"`
}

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

// Message is a message type.
type Message struct {
	// FullName is the proto full name; Package and File where it is
	// declared.
	FullName string `json:"full_name"`
	Package  string `json:"package"`
	File     string `json:"file"`
	// Name is the collision-free SDK name of the top-level type this one is
	// (or is nested in); Path is its nesting below that, empty for top-level:
	// Hold.Window has Name "Hold" and Path ["Window"]. Backends join them as
	// their language does (Go: Hold_Window).
	Name string   `json:"name"`
	Path []string `json:"path,omitempty"`
	// ProtoName is the simple proto name.
	ProtoName string `json:"proto_name"`
	// Resource is the resource type this message is, if any.
	Resource string `json:"resource,omitempty"`
	// MapEntry marks a synthesized map entry message.
	MapEntry bool `json:"map_entry,omitempty"`

	Fields []*Field `json:"fields"`
	Oneofs []string `json:"oneofs,omitempty"`

	Doc        string `json:"doc,omitempty"`
	Deprecated bool   `json:"deprecated,omitempty"`
}

// Field is one message field.
type Field struct {
	// Name is the proto name ("page_size"); JSONName its JSON name.
	Name     string `json:"name"`
	JSONName string `json:"json_name"`
	Number   int    `json:"number"`
	// Type is the scalar kind ("string", "int32", "bool", "bytes", "double"
	// …), "message" or "enum"; TypeName the message or enum full name.
	Type     string `json:"type"`
	TypeName string `json:"type_name,omitempty"`
	// Repeated, Map (with MapKey/MapValue kinds or full names), Optional
	// (proto3 optional), Oneof (the oneof's name).
	Repeated bool   `json:"repeated,omitempty"`
	Map      bool   `json:"map,omitempty"`
	MapKey   string `json:"map_key,omitempty"`
	MapValue string `json:"map_value,omitempty"`
	Optional bool   `json:"optional,omitempty"`
	Oneof    string `json:"oneof,omitempty"`
	// Behaviors are google.api.field_behavior values: REQUIRED,
	// OUTPUT_ONLY, INPUT_ONLY, IMMUTABLE, OPTIONAL, IDENTIFIER …
	Behaviors []string `json:"behaviors,omitempty"`
	// Reference is the google.api.resource_reference: Type or ChildType.
	Reference *Reference `json:"reference,omitempty"`

	Doc        string `json:"doc,omitempty"`
	Deprecated bool   `json:"deprecated,omitempty"`
}

// Reference is a field's google.api.resource_reference.
type Reference struct {
	Type      string `json:"type,omitempty"`
	ChildType string `json:"child_type,omitempty"`
}

// Enum is an enum type.
type Enum struct {
	FullName  string       `json:"full_name"`
	Package   string       `json:"package"`
	File      string       `json:"file"`
	Name      string       `json:"name"`
	Path      []string     `json:"path,omitempty"`
	ProtoName string       `json:"proto_name"`
	Values    []*EnumValue `json:"values"`

	Doc        string `json:"doc,omitempty"`
	Deprecated bool   `json:"deprecated,omitempty"`
}

// EnumValue is one enum value.
type EnumValue struct {
	Name   string `json:"name"`
	Number int    `json:"number"`
	Doc    string `json:"doc,omitempty"`
}

// ErrorDomain is an enum declared as error reasons with
// (service.v1.error_domain).
type ErrorDomain struct {
	// Domain is the google.rpc.ErrorInfo domain ("shop.acme.example").
	Domain string `json:"domain"`
	// Enum is the enum's full name; Package its proto package.
	Enum    string         `json:"enum"`
	Package string         `json:"package"`
	Reasons []*ErrorReason `json:"reasons"`
}

// ErrorReason is one reason (service.v1.error_reason).
type ErrorReason struct {
	// Reason is the ErrorInfo reason as sent: the value name without the
	// enum's prefix ("HOLD_NOT_ACTIVE").
	Reason string `json:"reason"`
	// Name is the sentinel's PascalCase stem ("HoldNotActive"); backends
	// prefix it (Go: ErrHoldNotActive).
	Name string `json:"name"`
	// Code is the google.rpc.Code name ("FAILED_PRECONDITION").
	Code        string `json:"code"`
	Description string `json:"description,omitempty"`
	Fix         string `json:"fix,omitempty"`
	// Detail is the detail kind the reason's errors carry: "BadRequest",
	// "ResourceInfo", "PreconditionFailure" or empty.
	Detail    string `json:"detail,omitempty"`
	Retryable bool   `json:"retryable,omitempty"`
	// Packages that declare this reason in this domain (a reason shared by
	// several packages' enums is one reason).
	Packages []string `json:"packages"`
}

// Message looks up a message by full name.
func (a *API) Message(full string) *Message { return a.messages[full] }

// Enum looks up an enum by full name.
func (a *API) Enum(full string) *Enum { return a.enums[full] }

// Resource looks up a resource by type.
func (a *API) Resource(typ string) *Resource { return a.resources[typ] }

// Service looks up a top-level service by Name.
func (a *API) Service(name string) *Service { return a.services[name] }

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

// Field looks up a field of a message by proto name.
func (m *Message) Field(name string) *Field {
	for _, f := range m.Fields {
		if f.Name == name {
			return f
		}
	}
	return nil
}

// Has reports whether the field has the field behavior b ("REQUIRED").
func (f *Field) Has(b string) bool {
	for _, x := range f.Behaviors {
		if x == b {
			return true
		}
	}
	return false
}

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
