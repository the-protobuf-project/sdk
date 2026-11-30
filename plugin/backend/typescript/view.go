// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

// view.go builds what the templates render: the client, one class per
// service node, the types, the errors.

import (
	"fmt"
	"sort"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/sdk/plugin/config"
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

// grpcCodes are the gRPC status codes, with their error classes.
var grpcCodes = []codeView{
	{0, "OK", "", 200, ""},
	{1, "CANCELLED", "CancelledError", 499, "The call was cancelled, typically by the caller (an aborted signal)."},
	{2, "UNKNOWN", "UnknownError", 500, "An unknown error."},
	{3, "INVALID_ARGUMENT", "InvalidArgumentError", 400, "The request is invalid; violations names the fields."},
	{4, "DEADLINE_EXCEEDED", "DeadlineExceededError", 504, "The call did not finish within its timeout."},
	{5, "NOT_FOUND", "NotFoundError", 404, "The resource does not exist."},
	{6, "ALREADY_EXISTS", "AlreadyExistsError", 409, "The resource already exists."},
	{7, "PERMISSION_DENIED", "PermissionDeniedError", 403, "The caller may not do this."},
	{8, "RESOURCE_EXHAUSTED", "ResourceExhaustedError", 429, "A quota or limit is exhausted."},
	{9, "FAILED_PRECONDITION", "FailedPreconditionError", 400, "The system is not in the state the call needs."},
	{10, "ABORTED", "AbortedError", 409, "The call was aborted, typically by a concurrency conflict (an etag mismatch); retry the read-modify-write."},
	{11, "OUT_OF_RANGE", "OutOfRangeError", 400, "A value is out of range."},
	{12, "UNIMPLEMENTED", "UnimplementedError", 501, "The server does not implement the method."},
	{13, "INTERNAL", "InternalError", 500, "An internal server error."},
	{14, "UNAVAILABLE", "UnavailableError", 503, "The service is unavailable; the client retries these."},
	{15, "DATA_LOSS", "DataLossError", 500, "Unrecoverable data loss."},
	{16, "UNAUTHENTICATED", "UnauthenticatedError", 401, "The call has no valid credentials."},
}

func codeClass(name string) string {
	for _, c := range grpcCodes {
		if c.Name == name {
			return c.Class
		}
	}
	return "UnknownError"
}

func (g *gen) view() (*sdkView, error) {
	if g.v != nil {
		return g.v, nil
	}
	c := g.api.Client
	v := &sdkView{
		Client: g.tsCfg.Client, ErrorClass: g.tsCfg.Client + "Error", Package: g.tsCfg.Package,
		Name: g.cfg.Name, Title: g.cfg.Title, Description: strings.TrimSpace(g.cfg.Description),
		Version: g.in.Version, Homepage: g.cfg.Homepage, Repo: g.tsCfg.Repository, Organization: g.cfg.Organization,
		Endpoint: c.Endpoint(), TLS: c.TLS, EnvPrefix: c.EnvPrefix,
		Auth: c.Auth, AuthHeader: c.AuthHeader, AuthEnv: c.AuthEnv,
		TimeoutMS: int(c.TimeoutSeconds * 1000), MaxRetries: c.MaxRetries, NodeVersion: g.tsCfg.NodeVersion,
		Header: g.licenseHeader("//"), Gapics: g.gapics,
	}
	v.Banner = v.Header + "// Code generated by protoc-gen-sdk " + g.in.Version + ". DO NOT EDIT.\n"
	switch c.Auth {
	case config.AuthAPIKey:
		v.AuthOption = "apiKey"
	case config.AuthBearer:
		v.AuthOption = "authToken"
	}
	for _, k := range sortedKeys(c.Metadata) {
		v.Metadata = append(v.Metadata, [2]string{k, c.Metadata[k]})
	}
	byName := map[string]*svcView{}
	var build func(n *ir.Service, root, parent *svcView) (*svcView, error)
	build = func(n *ir.Service, root, parent *svcView) (*svcView, error) {
		s := &svcView{Node: n, Field: ir.Camel(n.Name), Class: n.TypeName, Key: ir.Camel(n.Key), Doc: strings.TrimSpace(n.Doc), Root: root, Parent: parent}
		if root == nil {
			s.Root = s
			s.File = "resources/" + ir.Kebab(n.Key)
			s.DocFile = "docs/" + ir.Kebab(n.Key) + ".md"
			s.ExampleFile = "examples/" + ir.Kebab(n.Key) + ".ts"
		} else {
			s.File = root.File
		}
		var path []string
		for _, p := range n.Path {
			path = append(path, ir.Camel(p))
		}
		s.Access = strings.Join(path, ".")
		gp := g.gapicFor(n.Package)
		if gp == nil || gp.Clients[n.ProtoName] == nil {
			return nil, fmt.Errorf("sdk: typescript: no GAPIC client for %s", n.Proto)
		}
		gc := gp.Clients[n.ProtoName]
		s.GapicClass, s.GapicFile = gc.Class, gc.File
		for _, m := range n.Methods {
			mv, err := g.methodView(m, gc)
			if err != nil {
				return nil, err
			}
			mv.Svc = s
			s.Methods = append(s.Methods, mv)
		}
		v.All = append(v.All, s)
		for _, ch := range n.Children {
			cv, err := build(ch, s.Root, s)
			if err != nil {
				return nil, err
			}
			s.Children = append(s.Children, cv)
		}
		return s, nil
	}
	for _, n := range g.api.Services {
		if n.StubOnly() {
			continue // its types and GAPIC stub only
		}
		s, err := build(n, nil, nil)
		if err != nil {
			return nil, err
		}
		v.Roots = append(v.Roots, s)
		byName[n.Name] = s
		if !n.Hidden {
			v.Visible = append(v.Visible, s)
		}
		v.Keys = append(v.Keys, s.Key)
	}
	for _, s := range v.All {
		for _, n := range s.Node.Nested {
			if t := byName[n]; t != nil {
				s.Nested = append(s.Nested, t)
			}
		}
	}
	v.Codes = grpcCodes
	g.typesView(v)
	g.reasonsView(v)
	g.testsView(v)
	g.v = v
	return v, nil
}

func (g *gen) gapicFor(pkg string) *gapicPackage {
	for _, p := range g.gapics {
		if p.ProtoPackage == pkg {
			return p
		}
	}
	return nil
}

func (g *gen) methodView(m *ir.Method, gc *gapicClient) (*methodView, error) {
	mv := &methodView{M: m, Name: methodName(m), Call: gc.Calls[m.RPC], Params: g.types.tsName(m.Input), Doc: strings.TrimSpace(m.Doc)}
	if m.Output != "" {
		mv.Result = g.types.tsName(m.Output)
	}
	if m.Pagination != nil && gc.Paged[m.RPC] {
		p := m.Pagination
		mv.Paged = true
		mv.Items, mv.Token, mv.PageTk = jsName(p.ItemsField), jsName(p.NextPageTokenField), jsName(p.PageTokenField)
		if p.ItemIsMessage {
			mv.Item = g.types.tsName(p.ItemType)
		} else {
			md := g.types.message(m.Output)
			if md != nil {
				if fd := md.Fields().ByName(protoreflect.Name(p.ItemsField)); fd != nil {
					mv.Item = g.types.elemType(fd)
				}
			}
			if mv.Item == "" {
				mv.Item = "unknown"
			}
		}
	}
	for _, r := range m.Required {
		mv.Required = append(mv.Required, jsName(r))
	}
	return mv, nil
}

// typesView fills the messages and enums.
func (g *gen) typesView(v *sdkView) {
	irMsg := map[string]*ir.Message{}
	for _, m := range g.api.Messages {
		irMsg[m.FullName] = m
	}
	for _, m := range g.api.Messages {
		if m.MapEntry {
			continue
		}
		md := g.types.message(m.FullName)
		if md == nil {
			continue
		}
		mv := g.msgView(md, m)
		v.Messages = append(v.Messages, mv)
	}
	sort.SliceStable(v.Messages, func(i, j int) bool { return v.Messages[i].Name < v.Messages[j].Name })
	for _, e := range g.api.Enums {
		ev := &enumView{Name: g.types.tsName(e.FullName), Full: e.FullName, Doc: strings.TrimSpace(e.Doc), Deprecated: e.Deprecated}
		for _, val := range e.Values {
			ev.Values = append(ev.Values, enumValueView{Name: val.Name, Number: val.Number, Doc: strings.TrimSpace(val.Doc)})
		}
		v.Enums = append(v.Enums, ev)
	}
	sort.SliceStable(v.Enums, func(i, j int) bool { return v.Enums[i].Name < v.Enums[j].Name })
	for _, d := range g.types.google {
		full := string(d.FullName())
		switch t := d.(type) {
		case protoreflect.MessageDescriptor:
			if t.IsMapEntry() {
				continue
			}
			if sp, ok := wkt[full]; ok {
				v.Google = append(v.Google, &msgView{Name: g.types.tsName(full), Full: full, Special: sp, Refs: g.types.name})
				continue
			}
			v.Google = append(v.Google, g.msgView(t, nil))
		case protoreflect.EnumDescriptor:
			if sp, ok := wkt[full]; ok {
				v.Google = append(v.Google, &msgView{Name: g.types.tsName(full), Full: full, Special: sp, Refs: g.types.name})
				continue
			}
			ev := &enumView{Name: g.types.tsName(full), Full: full, Doc: descComment(t)}
			for i := 0; i < t.Values().Len(); i++ {
				val := t.Values().Get(i)
				ev.Values = append(ev.Values, enumValueView{Name: string(val.Name()), Number: int(val.Number()), Doc: descComment(val)})
			}
			v.GEnums = append(v.GEnums, ev)
		}
	}
}

// msgView is a message for types.ts; m is its IR message (docs, field
// behaviors), nil for a google.* one.
func (g *gen) msgView(md protoreflect.MessageDescriptor, m *ir.Message) *msgView {
	full := string(md.FullName())
	mv := &msgView{Name: g.types.tsName(full), Full: full}
	if m != nil {
		mv.Doc, mv.Deprecated, mv.Resource = strings.TrimSpace(m.Doc), m.Deprecated, m.Resource
		if r := g.api.Resource(m.Resource); r != nil {
			mv.Patterns = r.Patterns
		}
	} else {
		mv.Doc = descComment(md)
	}
	for i := 0; i < md.Fields().Len(); i++ {
		fd := md.Fields().Get(i)
		typ, opt := g.types.fieldType(fd)
		fv := &fieldView{Name: jsName(string(fd.Name())), Proto: string(fd.Name()), Type: typ, Optional: opt}
		if m != nil {
			if f := m.Field(string(fd.Name())); f != nil {
				fv.Doc, fv.Deprecated = strings.TrimSpace(f.Doc), f.Deprecated
				for _, b := range f.Behaviors {
					if n := behaviorNote(b); n != "" {
						fv.Notes = append(fv.Notes, n)
					}
				}
			}
		} else {
			fv.Doc = descComment(fd)
		}
		mv.Fields = append(mv.Fields, fv)
	}
	for i := 0; i < md.Oneofs().Len(); i++ {
		o := md.Oneofs().Get(i)
		if o.IsSynthetic() {
			continue
		}
		ov := &oneofView{Name: jsName(string(o.Name()))}
		for j := 0; j < o.Fields().Len(); j++ {
			ov.Cases = append(ov.Cases, jsName(string(o.Fields().Get(j).Name())))
		}
		mv.Oneofs = append(mv.Oneofs, ov)
	}
	return mv
}

func behaviorNote(b string) string {
	switch b {
	case "REQUIRED":
		return "Required."
	case "OUTPUT_ONLY":
		return "Output only: set by the server."
	case "INPUT_ONLY":
		return "Input only: not returned."
	case "IMMUTABLE":
		return "Immutable once set."
	case "IDENTIFIER":
		return "The resource's name."
	}
	return ""
}

// descComment is a descriptor's leading comment, when the descriptors
// carry source info.
func descComment(d protoreflect.Descriptor) string {
	loc := d.ParentFile().SourceLocations().ByDescriptor(d)
	return strings.TrimSpace(loc.LeadingComments)
}

func (g *gen) reasonsView(v *sdkView) {
	if !g.cfg.Errors.SentinelsEnabled() {
		return
	}
	allowed := map[string]bool{}
	for _, d := range g.cfg.Errors.Domains {
		allowed[d] = true
	}
	byName := map[string]*reasonView{}
	for _, d := range g.api.Errors {
		if len(allowed) > 0 && !allowed[d.Domain] {
			continue
		}
		for _, r := range d.Reasons {
			if rv := byName[r.Name]; rv != nil {
				if !contains(rv.Domains, d.Domain) {
					rv.Domains = append(rv.Domains, d.Domain)
				}
				continue
			}
			rv := &reasonView{
				Name: r.Name, Reason: r.Reason, Domain: d.Domain, Domains: []string{d.Domain}, Code: r.Code, Class: codeClass(r.Code),
				Description: r.Description, Fix: r.Fix, Detail: r.Detail, Retryable: r.Retryable, Guard: "is" + r.Name,
			}
			byName[r.Name] = rv
			v.Reasons = append(v.Reasons, *rv)
		}
	}
	// Domains collected after the first copy was appended.
	for i := range v.Reasons {
		v.Reasons[i].Domains = byName[v.Reasons[i].Name].Domains
		sort.Strings(v.Reasons[i].Domains)
	}
	if len(v.Reasons) > 0 {
		v.Reason = &v.Reasons[0]
	}
}

// Tree is the node and every node below it, depth first.
func (s *svcView) Tree() []*svcView {
	out := []*svcView{s}
	for _, c := range s.Children {
		out = append(out, c.Tree()...)
	}
	return out
}
