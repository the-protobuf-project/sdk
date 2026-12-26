// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package python

import "github.com/the-protobuf-project/sdk/plugin/ir"

// grpcCode is one gRPC status code and its error class.
type grpcCode struct {
	Code  string // "NOT_FOUND"
	Class string // "NotFoundError"
	Doc   string
}

var grpcCodes = []grpcCode{
	{"CANCELLED", "CancelledError", "The call was cancelled, typically by the caller."},
	{"UNKNOWN", "UnknownError", "An unknown error."},
	{"INVALID_ARGUMENT", "InvalidArgumentError", "The request is invalid; violations name the fields at fault."},
	{"DEADLINE_EXCEEDED", "DeadlineExceededError", "The call did not finish within its timeout."},
	{"NOT_FOUND", "NotFoundError", "A resource the call names does not exist."},
	{"ALREADY_EXISTS", "AlreadyExistsError", "The resource the call would create exists already."},
	{"PERMISSION_DENIED", "PermissionDeniedError", "The caller may not do this."},
	{"RESOURCE_EXHAUSTED", "ResourceExhaustedError", "A quota or capacity is exhausted."},
	{"FAILED_PRECONDITION", "FailedPreconditionError", "The system is not in the state the call needs."},
	{"ABORTED", "AbortedError", "The call was aborted, typically by a concurrency conflict (an etag mismatch)."},
	{"OUT_OF_RANGE", "OutOfRangeError", "A value is outside the valid range."},
	{"UNIMPLEMENTED", "UnimplementedError", "The server does not implement the method."},
	{"INTERNAL", "InternalServerError", "The server failed."},
	{"UNAVAILABLE", "UnavailableError", "The server is unavailable; the call may be retried."},
	{"DATA_LOSS", "DataLossError", "Unrecoverable data loss."},
	{"UNAUTHENTICATED", "AuthenticationError", "The call carries no valid credentials."},
}

// view is the whole SDK as the templates see it.
type view struct {
	Name, Title, Description string
	Module, Dist, Repository string
	Client, AsyncClient      string
	ErrorBase                string
	Version                  string
	PythonVersion            string
	PythonVersions           []string // the CI matrix
	PyTarget                 string   // ruff's target-version: "py310"

	Endpoint                             string
	TLS                                  bool
	EnvPrefix                            string
	EnvEndpoint, EnvInsecure, EnvCAFile  string
	Auth, AuthHeader, AuthEnv, AuthParam string
	Metadata                             [][2]string
	Timeout                              string // Python literal: "30.0" or "None"
	MaxRetries                           int

	Packages []*pkgView
	Roots    []*svcView // every top-level service, hidden ones included
	Visible  []*svcView // top-level services that are client attributes
	All      []*svcView // every node, depth first
	Types    []*typeView
	// TypeGroups are the types by GAPIC package, for types.py's imports.
	TypeGroups []*typeGroup
	Codes      []grpcCode
	Reasons    []*reasonView
	Domains    []string
	Sentinel   bool

	// Sample is the method the README, examples and tests lead with; List
	// a paged method, if any.
	Sample, SampleList *methodView
}

// pkgView is one proto package GAPIC generates.
type pkgView struct {
	Proto string // "acme.shop.v1"
	// GAPIC is GAPIC's own dotted path ("acme.shop_v1"); Import its path
	// under the SDK ("acme._gapic.acme.shop_v1"); Dir its directory.
	GAPIC, Import, Dir string
	// Files are the proto files GAPIC generates from.
	Files []string
}

// svcView is one service node.
type svcView struct {
	Node       *ir.Service
	Attr       string // "books"
	Class      string // "ShelfBookService"
	AsyncClass string // "AsyncShelfBookService"
	Module     string // its root's resources module: "shelves"
	Key        string
	Access     string // "client.shelves.books"
	Root       *svcView
	Pkg        *pkgView
	// GAPICModule is the service's module under services/ ("shelf_service");
	// GAPICClient, GAPICAsync, Transport, AsyncTransport GAPIC's classes.
	GAPICModule, GAPICClient, GAPICAsync, Transport, AsyncTransport string
	Methods                                                         []*methodView
	Children                                                        []*svcView
	Nested                                                          []*svcView
	Doc                                                             string
	DocFile                                                         string
}

// methodView is one method.
type methodView struct {
	M         *ir.Method
	S         *svcView
	Name      string // "create"
	GAPICName string // "create_shelf"
	Request   string // "CreateShelfRequest"
	Result    string // "Shelf"; empty for google.protobuf.Empty
	Params    []*paramView
	Required  []string // proto names
	Doc       string
	Paged     bool
	Item      string // the page's item type
	ItemsAttr string
	TokenAttr string // the request's page token attribute
	NextAttr  string // the response's next page token attribute
	// HTTP is "POST /v1/shelves", for docs.
	HTTP string
	// SampleArgs are the REQUIRED keyword arguments with sample values
	// ("shelf=Shelf()"); ItemSample a sample page item.
	SampleArgs, ItemSample string
	// SampleArgList are SampleArgs one by one, for pycall.
	SampleArgList []string
}

// paramView is one keyword argument: one request field.
type paramView struct {
	Arg      string // keyword
	Attr     string // proto-plus attribute
	Proto    string
	Hint     string
	Required bool
	Doc      string
	// Sample is a Python literal for tests and docs.
	Sample string
}

// typeView is one exported type.
type typeView struct {
	Name   string // the SDK name ("InventoryLabel")
	Class  string // GAPIC's class name ("Label")
	From   string // the GAPIC types package ("._gapic.acme.inventory_v1.types")
	Enum   bool
	Doc    string
	Proto  string
	Rename bool
}

// typeGroup is the types of one GAPIC types package: Plain are imported
// under their own names, Renamed under their SDK names.
type typeGroup struct {
	From    string
	Plain   []string
	Renamed []*typeView
}

// reasonView is one error reason constant.
type reasonView struct {
	Const, Reason, Domain, Code, Description, Fix string
}
