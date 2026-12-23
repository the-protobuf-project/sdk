// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

import (
	"github.com/the-protobuf-project/sdk/plugin/ir"
)

// sdkView is what every template sees.
type sdkView struct {
	Client, ErrorClass, Package, Name, Title, Description string
	Version, Homepage, Repo, Organization                 string
	Endpoint                                              string // host:port
	TLS                                                   bool
	EnvPrefix                                             string
	Auth, AuthHeader, AuthEnv, AuthOption                 string
	Metadata                                              [][2]string
	TimeoutMS                                             int
	MaxRetries                                            int
	NodeVersion                                           string
	Header                                                string // license header, // comments
	Banner                                                string // header + "Code generated" line

	Roots   []*svcView // top-level services, hidden ones included
	Visible []*svcView // the client's properties
	All     []*svcView // every node
	Keys    []string   // per-service option keys, in order

	Messages []*msgView
	Enums    []*enumView
	Google   []*msgView // google.* messages, hand-written WKTs included (Special set)
	GEnums   []*enumView

	Codes   []codeView
	Reasons []reasonView
	Gapics  []*gapicPackage

	// Tests are one call per method; the focused tests use First (a unary
	// method with a result), Paged (a paged one), Required (one with a
	// required field).
	Tests                  []*testCase
	First, Paged, Required *testCase
	PageItem               string // an item of Paged's page, a TypeScript literal
	// PerGapic is one call per GAPIC client class, for the test that the
	// clients are told apart without their class names.
	PerGapic []*testCase
	Reason   *reasonView
}

type svcView struct {
	Node   *ir.Service
	Field  string // property name: "shelves"
	Class  string // "ShelfService"
	Key    string // per-service option key: "shelves"
	Doc    string
	Root   *svcView
	Parent *svcView
	// File is the module the class is declared in, from src/
	// ("resources/shelves"); every node of a tree shares its root's.
	File        string
	GapicClass  string
	GapicFile   string
	Methods     []*methodView
	Children    []*svcView
	Nested      []*svcView // other top-level services, from sdk.yaml's nest
	Access      string     // "shelves.books"
	DocFile     string     // docs/shelves.md
	ExampleFile string     // examples/shelves.ts
}

type methodView struct {
	M      *ir.Method
	Name   string // "create"
	Call   string // GAPIC inner call: "createShelf"
	Params string // request type: "CreateShelfRequest"
	Result string // response type, or "" for google.protobuf.Empty
	Paged  bool
	Item   string // page item type
	Items  string // items field, protobuf.js name
	Token  string // next page token field, protobuf.js name
	PageTk string // request page token field, protobuf.js name
	// Required are the request's required fields, protobuf.js names.
	Required []string
	Doc      string
	Svc      *svcView
}

type msgView struct {
	Name       string
	Full       string
	Doc        string
	Deprecated bool
	Special    string // the hand-written well-known type it is, if any
	Refs       map[string]string
	Resource   string
	Patterns   []string
	Fields     []*fieldView
	Oneofs     []*oneofView
}

type fieldView struct {
	Name       string // protobuf.js name
	Proto      string
	Type       string
	Optional   bool
	Doc        string
	Notes      []string // field behaviors, as sentences
	Deprecated bool
}

type oneofView struct {
	Name  string
	Cases []string
}

type enumView struct {
	Name       string
	Full       string
	Doc        string
	Deprecated bool
	Values     []enumValueView
}

type enumValueView struct {
	Name   string
	Number int
	Doc    string
}

type codeView struct {
	Code  int
	Name  string // "NOT_FOUND"
	Class string // "NotFoundError"; empty for OK
	HTTP  int
	Doc   string
}

type reasonView struct {
	Name, Reason, Domain, Code, Class, Description, Fix, Detail string
	Domains                                                     []string
	Retryable                                                   bool
	Guard                                                       string // "isBookLent"
}
