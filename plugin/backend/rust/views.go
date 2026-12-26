// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rust

import "github.com/the-protobuf-project/sdk/plugin/ir"

// view is the whole SDK as the templates see it.
type view struct {
	Name, Title, Description string
	Crate, Lib, Repository   string
	Client                   string
	Version, RustVersion     string

	Endpoint                 string
	TLS                      bool
	EnvPrefix                string
	EnvEndpoint, EnvInsecure string
	Auth, AuthHeader         string
	AuthEnv, AuthMethod      string
	Metadata                 [][2]string
	TimeoutMillis            int64
	MaxRetries               int

	Packages []*pkgView
	Roots    []*svcView // every top-level service, hidden ones included
	Visible  []*svcView // top-level services that are client accessors
	All      []*svcView // every node, depth first
	Types    []*typeView
	// TypeGroups are the types by GAPIC crate, for lib.rs's re-exports.
	TypeGroups []*typeGroup
	Codes      []grpcCode
	Reasons    []*reasonView

	// Sample is the method the README, examples and tests lead with;
	// SampleList a paged method, if any.
	Sample, SampleList *methodView
	// GoogleCrates are the published google-cloud-* crates of the Google
	// packages the API's messages use (google.type ...), re-exported from
	// the crate root like wkt.
	GoogleCrates []*googleCrate
	// RequiredSample is a method with a REQUIRED field, for the tests.
	RequiredSample *methodView
	// ReadmeTypes are the crate root's names the samples use.
	ReadmeTypes []string
}

// googleCrate is a published crate of a Google proto package.
type googleCrate struct {
	Package, Crate, Lib, Proto string
}

// pkgView is one proto package: one GAPIC crate.
type pkgView struct {
	Proto string // "acme.shop.v1"
	// Crate is the GAPIC crate ("acme-shop-gapic-acme-shop-v1"), Lib its
	// library name, Dir its directory in the repository.
	Crate, Lib, Dir string
	// APIPath is the directory of its proto files ("acme/shop/v1").
	APIPath string
	// Files are its proto files.
	Files []string
	// Services are the full names of its selected services.
	Services    []string
	DefaultHost string
}

// svcView is one service node.
type svcView struct {
	Node   *ir.Service
	Field  string // "books"
	Type   string // "ShelfBookService"
	Module string // its root's module: "shelves"
	Key    string
	Access string // "client.shelves().books()"
	Root   *svcView
	Pkg    *pkgView
	// GAPIC is librarian's client type ("ShelfService").
	GAPIC    string
	Methods  []*methodView
	Children []*svcView
	// Nested are other top-level services reachable from this one
	// (sdk.yaml nest).
	Nested []*svcView
	// Tree is a root and every node under it, depth first.
	Tree    []*svcView
	Doc     string
	DocFile string
}

// methodView is one method.
type methodView struct {
	M         *ir.Method
	S         *svcView
	Name      string // "create"
	GAPICName string // "create_shelf"
	Request   string // "CreateShelfRequest"
	// Result is the result type, "()" for google.protobuf.Empty.
	Result   string
	Empty    bool
	Required []*requiredView
	Doc      string
	Paged    bool
	Item     string // the page's item type
	// HTTP is "POST /v1/shelves", for docs.
	HTTP string
	// Sample is a Rust expression building a request with every REQUIRED
	// field set.
	Sample string
	// TestName is its test's name: "shelves_books_create".
	TestName string
}

// requiredView is one REQUIRED field, checked before the call.
type requiredView struct {
	Field string // the Rust field ("parent")
	Proto string
}

// typeView is one re-exported type.
type typeView struct {
	Name  string // the SDK name ("InventoryLabel")
	Class string // the GAPIC crate's name ("Label")
	Lib   string // the GAPIC crate's library
	Enum  bool
	Doc   string
	Proto string
	// Module is the GAPIC module of the type's nested types ("book"), and
	// SDKModule its re-exported name; empty when it has none.
	Module, SDKModule string
}

// typeGroup is the types of one GAPIC crate.
type typeGroup struct {
	Lib   string
	Types []*typeView
}

// grpcCode is one status code, for docs.
type grpcCode struct {
	Code, Variant, Doc string
}

var grpcCodes = []grpcCode{
	{"CANCELLED", "Cancelled", "The call was cancelled, typically by the caller."},
	{"UNKNOWN", "Unknown", "An unknown error."},
	{"INVALID_ARGUMENT", "InvalidArgument", "The request is invalid; a REQUIRED field left unset fails with this before the call."},
	{"DEADLINE_EXCEEDED", "DeadlineExceeded", "The call did not finish within its timeout."},
	{"NOT_FOUND", "NotFound", "A resource the call names does not exist."},
	{"ALREADY_EXISTS", "AlreadyExists", "The resource the call would create exists already."},
	{"PERMISSION_DENIED", "PermissionDenied", "The caller may not do this."},
	{"RESOURCE_EXHAUSTED", "ResourceExhausted", "A quota or capacity is exhausted."},
	{"FAILED_PRECONDITION", "FailedPrecondition", "The system is not in the state the call needs."},
	{"ABORTED", "Aborted", "The call was aborted, typically by a concurrency conflict (an etag mismatch)."},
	{"OUT_OF_RANGE", "OutOfRange", "A value is outside the valid range."},
	{"UNIMPLEMENTED", "Unimplemented", "The server does not implement the method."},
	{"INTERNAL", "Internal", "The server failed."},
	{"UNAVAILABLE", "Unavailable", "The server is unavailable; the call is retried."},
	{"DATA_LOSS", "DataLoss", "Unrecoverable data loss."},
	{"UNAUTHENTICATED", "Unauthenticated", "The call carries no valid credentials."},
}

// reasonView is one error reason.
type reasonView struct {
	Variant, Reason, Domain, Code, Description, Fix string
}
