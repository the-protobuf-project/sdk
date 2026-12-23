// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

import (
	"fmt"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/ir"
)

// sdkView is what every facade template sees.
type sdkView struct {
	Pkg, Module, Title, Name, Description string
	Endpoint                              string
	EnvEndpoint, EnvInsecure, EnvCAFile   string
	Auth, AuthHeader, AuthEnv             string
	TLS                                   bool
	MaxRetries                            int
	Timeout                               string
	Metadata                              map[string]string
	Keys                                  []string

	// Roots are the top-level services, hidden ones included; Visible the
	// client's fields; All every node.
	Roots   []*svcView
	Visible []*svcView
	All     []*svcView

	Codes         []codeView
	Reasons       []reasonView
	Example       string // a reason sentinel's stem, for docs
	ExampleReason string
	ExampleList   string // "Holds.ListAutoPaging(ctx, &acme.ListShelvesRequest{Parent: \"shelves/my-shelf\"})"
	// QuickStart is the README's first call, its required fields set, and
	// QuickImports the packages it needs besides the root package.
	QuickStart string
	// ExampleListDoc is ExampleList on one line, for doc comments.
	ExampleListDoc string
	QuickImports   []string

	GoVersion string
	Repo      string

	// Tests are one call per method, for the generated tests; First,
	// Required, Paged and Other pick the methods the focused tests use.
	Tests                []*testCase
	First, Required      *testCase
	Paged, Other         *testCase
	TestCode, TestDomain string
}

// testCase is one method as the generated tests call it.
type testCase struct {
	Name, Path, Access, Method, Key string
	Params, Out                     string
	Result, Paged                   bool
	Fill                            []string
	Missing                         string
	ItemsField, PageTokenField      string
	NextTokenField, NextTokenGo     string
}

type svcView struct {
	Node   *ir.Service
	Field  string
	Type   string
	Key    string
	Doc    string
	Root   *svcView
	Parent *svcView
	// GAPIC is the internal GAPIC package and GAPICClient the node's client
	// type in it ("ShelfClient").
	GAPIC       *gapicPackage
	GAPICClient string
	Methods     []*methodView
	Children    []*svcView
	Nested      []*svcView
	Modify      *modifyView
	// File is the facade file, "holds.go".
	File string
	// DocFile is docs/<key>.md for roots.
	DocFile string
}

// IsRoot reports a top-level service.
func (s *svcView) IsRoot() bool { return s.Parent == nil }

// DocComment is the facade type's Go doc, without comment markers.
func (s *svcView) DocComment() string {
	var b strings.Builder
	if s.IsRoot() {
		fmt.Fprintf(&b, "%s is client.%s, the methods of %s.", s.Type, s.Field, s.Node.Proto)
	} else {
		fmt.Fprintf(&b, "%s is client.%s, the %s methods of %s.", s.Type, s.Access(), s.Node.Resource, s.Node.Proto)
	}
	if d := strings.TrimSpace(s.Doc); d != "" && s.IsRoot() {
		b.WriteString("\n\n" + d)
	}
	return b.String()
}

// FieldDoc is the client field's one-line doc.
func (s *svcView) FieldDoc() string {
	d := firstSentence(s.Doc)
	if d == "" {
		return s.Field + " calls " + s.Node.Proto + "."
	}
	if rest, ok := strings.CutPrefix(d, s.Node.ProtoName+" "); ok {
		return s.Field + " " + rest
	}
	return s.Field + ": " + d
}

// Access is the expression of the node from a client c: "c.Webhooks.Deliveries".
func (s *svcView) Access() string { return strings.Join(s.Node.Path, ".") }

type methodView struct {
	M      *ir.Method
	Name   string
	RPC    string
	Params string // full name of the request message
	Result string // full name of the response message, "" for Empty
	Paged  bool
	Item   string // full name of the items' message ("" for scalars)
	ItemGo string // Go type of an item for scalar items ("string")
	Doc    string
	// Required are the REQUIRED request fields the facade checks before
	// calling.
	Required []requiredField
	// Fill are the request fields the generated tests set: every REQUIRED
	// field, scalars included.
	Fill []string
	// GAPICMethod is the GAPIC client's method (the RPC name).
	GAPICMethod string
	Verb        string
	// DocComment is the method's Go doc, without comment markers.
	DocComment string
}

type requiredField struct {
	Proto, GoName, Check string
}

type modifyView struct {
	Get, Update                       *methodView
	ResourceField, ResourceGo, MaskGo string
	NameGo                            string
}

type codeView struct{ Go, Name string }

type reasonView struct {
	Name, Reason, Code, GoCode, Domain, Description, Fix string
}

// grpcCodes are the status codes that get sentinels.
var grpcCodes = []codeView{
	{"Canceled", "CANCELLED"}, {"Unknown", "UNKNOWN"}, {"InvalidArgument", "INVALID_ARGUMENT"},
	{"DeadlineExceeded", "DEADLINE_EXCEEDED"}, {"NotFound", "NOT_FOUND"}, {"AlreadyExists", "ALREADY_EXISTS"},
	{"PermissionDenied", "PERMISSION_DENIED"}, {"ResourceExhausted", "RESOURCE_EXHAUSTED"},
	{"FailedPrecondition", "FAILED_PRECONDITION"}, {"Aborted", "ABORTED"}, {"OutOfRange", "OUT_OF_RANGE"},
	{"Unimplemented", "UNIMPLEMENTED"}, {"Internal", "INTERNAL"}, {"Unavailable", "UNAVAILABLE"},
	{"DataLoss", "DATA_LOSS"}, {"Unauthenticated", "UNAUTHENTICATED"},
}

func goCode(name string) string {
	for _, c := range grpcCodes {
		if c.Name == name {
			return c.Go
		}
	}
	return "Unknown"
}
