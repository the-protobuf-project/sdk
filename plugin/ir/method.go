// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Methods: AIP kinds, streaming shapes, paging and HTTP rules.

package ir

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

// HTTPRule is a method's REST binding (AIP-127), filled from the google.api.http
// option as kiln's API graph reports it.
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
