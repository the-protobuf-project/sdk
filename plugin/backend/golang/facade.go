// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

// facade.go builds the views the facade templates render: the client, one
// facade type per service node, the errors, the options.

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/reflect/protoreflect"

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

func (g *gen) view() (*sdkView, error) {
	if g.v != nil {
		return g.v, nil
	}
	v, err := g.buildView()
	g.v = v
	return v, err
}

func (g *gen) buildView() (*sdkView, error) {
	c := g.api.Client
	v := &sdkView{
		Pkg: g.pkg, Module: g.module, Title: g.cfg.Title, Name: g.cfg.Name, Description: g.cfg.Description,
		Endpoint:    fmt.Sprintf("%s:%d", c.Host, c.Port),
		EnvEndpoint: c.EnvPrefix + "_ENDPOINT", EnvInsecure: c.EnvPrefix + "_INSECURE", EnvCAFile: c.EnvPrefix + "_CA_FILE",
		Auth: c.Auth, AuthHeader: c.AuthHeader, AuthEnv: c.AuthEnv,
		TLS: c.TLS, MaxRetries: c.MaxRetries, Metadata: c.Metadata,
		Codes: grpcCodes, GoVersion: g.goCfg.GoVersion, Repo: g.goCfg.Repository,
	}
	if c.TimeoutSeconds > 0 {
		v.Timeout = fmt.Sprintf("%d", time.Duration(c.TimeoutSeconds*float64(time.Second)))
		v.Timeout = "time.Duration(" + v.Timeout + ")"
	}
	gapicOf := map[string]*gapicPackage{}
	for _, p := range g.gapics {
		gapicOf[p.ProtoPackage] = p
	}
	byName := map[string]*svcView{}
	var build func(n *ir.Service, root, parent *svcView) (*svcView, error)
	build = func(n *ir.Service, root, parent *svcView) (*svcView, error) {
		s := &svcView{Node: n, Field: n.Name, Type: n.TypeName, Key: n.Key, Doc: n.Doc, Parent: parent}
		if root == nil {
			root = s
			s.File = "service/" + n.Key + ".go"
			s.DocFile = "docs/" + n.Key + ".md"
		}
		s.Root = root
		s.GAPIC = gapicOf[n.Package]
		s.GAPICClient = s.GAPIC.Clients[n.ProtoName]
		for _, m := range n.Methods {
			mv, err := g.methodView(s, m)
			if err != nil {
				return nil, err
			}
			s.Methods = append(s.Methods, mv)
		}
		s.Modify = g.modifyView(s)
		v.All = append(v.All, s)
		for _, ch := range n.Children {
			cv, err := build(ch, root, s)
			if err != nil {
				return nil, err
			}
			s.Children = append(s.Children, cv)
		}
		return s, nil
	}
	for _, n := range g.api.Services {
		if n.StubOnly() {
			continue // its messages and gRPC stub only, in pb/
		}
		s, err := build(n, nil, nil)
		if err != nil {
			return nil, err
		}
		v.Roots = append(v.Roots, s)
		if !n.Hidden {
			v.Visible = append(v.Visible, s)
		}
		byName[n.Name] = s
		v.Keys = append(v.Keys, n.Key)
	}
	for _, s := range v.All {
		for _, n := range s.Node.Nested {
			if ns := byName[n]; ns != nil {
				s.Nested = append(s.Nested, ns)
			}
		}
	}
	// Errors.
	seen := map[string]bool{}
	for _, d := range g.api.Errors {
		for _, r := range d.Reasons {
			if seen[r.Name] {
				continue
			}
			seen[r.Name] = true
			v.Reasons = append(v.Reasons, reasonView{
				Name: r.Name, Reason: r.Reason, Code: r.Code, GoCode: goCode(r.Code), Domain: d.Domain,
				Description: r.Description, Fix: r.Fix,
			})
		}
	}
	if !g.cfg.Errors.SentinelsEnabled() {
		v.Reasons = nil
	}
	sort.Slice(v.Reasons, func(i, j int) bool { return v.Reasons[i].Name < v.Reasons[j].Name })
	if len(v.Reasons) > 0 {
		v.Example, v.ExampleReason = v.Reasons[0].Name, v.Reasons[0].Reason
	}
	for _, s := range v.All {
		for _, m := range s.Methods {
			if m.Paged && v.ExampleList == "" {
				t, _ := g.goName(m.Params)
				v.ExampleList = fmt.Sprintf("%s.%sAutoPaging(ctx, &%s%s)", s.Access(), m.Name, t, g.literal(g.message(m.Params), m.Fill, 0, httpNames(m.M)))
				v.ExampleListDoc = fmt.Sprintf("%s.%sAutoPaging(ctx, params)", s.Access(), m.Name)
			}
		}
	}
	if v.ExampleList == "" {
		v.ExampleList = "<Service>.ListAutoPaging(ctx, params)"
		v.ExampleListDoc = v.ExampleList
	}
	if len(v.Reasons) > 0 {
		v.TestCode, v.TestDomain = v.Reasons[0].GoCode, v.Reasons[0].Domain
	}
	g.testCases(v)
	if f := v.First; f != nil {
		t, _ := g.goName(f.Params)
		var names map[string]string
		for _, s := range v.All {
			for _, m := range s.Methods {
				if s.Access() == f.Access && m.Name == f.Method {
					names = httpNames(m.M)
				}
			}
		}
		v.QuickStart = fmt.Sprintf("res, err := client.%s.%s(ctx, &%s%s)", f.Access, f.Method, t, g.literal(g.message(f.Params), f.Fill, 1, names))
		v.QuickImports = g.snippetImports(v.QuickStart)
	}
	return v, nil
}

// snippetPackages are the packages snippet values may use, by name.
var snippetPackages = map[string]string{
	"timestamppb": "google.golang.org/protobuf/types/known/timestamppb",
	"durationpb":  "google.golang.org/protobuf/types/known/durationpb",
	"structpb":    "google.golang.org/protobuf/types/known/structpb",
	"fieldmaskpb": "google.golang.org/protobuf/types/known/fieldmaskpb",
	"interval":    "google.golang.org/genproto/googleapis/type/interval",
	"date":        "google.golang.org/genproto/googleapis/type/date",
	"datetime":    "google.golang.org/genproto/googleapis/type/datetime",
	"time":        "time",
}

var snippetQualifier = regexp.MustCompile(`\b([a-z][a-z0-9]*)\.[A-Z]`)

// snippetImports are the import paths code needs besides the root package:
// the SDK's type packages and the packages of snippetPackages it names.
func (g *gen) snippetImports(code string) []string {
	byName := map[string]string{}
	for path, name := range g.types.pkgName {
		if strings.HasPrefix(path, g.module+"/") {
			byName[name] = path
		}
	}
	seen := map[string]bool{}
	var out []string
	for _, m := range snippetQualifier.FindAllStringSubmatch(code, -1) {
		path, ok := byName[m[1]]
		if !ok {
			path, ok = snippetPackages[m[1]]
		}
		if ok && !seen[path] {
			seen[path] = true
			out = append(out, path)
		}
	}
	if strings.Contains(code, "time.Minute") || strings.Contains(code, "time.Now") {
		if !seen["time"] {
			out = append(out, "time")
		}
	}
	sort.Strings(out)
	return out
}

// goName is a type's Go name as the root package spells it:
// "shoppb.Hold".
func (g *gen) goName(full string) (string, bool) {
	id, ok := g.types.goName[full]
	if !ok {
		return full, false
	}
	return g.qualified(id), true
}

func (g *gen) message(full string) *protogen.Message {
	for _, f := range g.types.plugin.Files {
		var found *protogen.Message
		var walk func(ms []*protogen.Message)
		walk = func(ms []*protogen.Message) {
			for _, m := range ms {
				if string(m.Desc.FullName()) == full {
					found = m
				}
				walk(m.Messages)
			}
		}
		walk(f.Messages)
		if found != nil {
			return found
		}
	}
	return nil
}

func (g *gen) methodView(s *svcView, m *ir.Method) (*methodView, error) {
	mv := &methodView{
		M: m, Name: m.Name, RPC: m.RPC, Params: m.Input, Result: m.Output, Doc: m.Doc,
		GAPICMethod: m.RPC, Verb: m.Verb,
	}
	defer func() {
		var b strings.Builder
		fmt.Fprintf(&b, "%s calls %s", mv.Name, m.FullName)
		if mv.Paged {
			b.WriteString(", one page of it")
		}
		b.WriteString(".")
		if d := strings.TrimSpace(m.Doc); d != "" {
			b.WriteString("\n\n" + d)
		}
		if len(mv.Required) > 0 {
			var names []string
			for _, r := range mv.Required {
				names = append(names, "params."+r.GoName)
			}
			b.WriteString("\n\nRequired: " + strings.Join(names, ", ") + ".")
		}
		if mv.Paged {
			b.WriteString("\n\n" + mv.Name + "AutoPaging walks every page.")
		}
		mv.DocComment = b.String()
	}()
	mv.Paged = m.Pagination != nil
	if g.paged != nil {
		gp := g.paged[s.GAPIC.Name+"."+s.GAPICClient+"."+m.RPC]
		switch {
		case mv.Paged && !gp:
			g.api.Warnings = append(g.api.Warnings, fmt.Sprintf("%s looks paged (AIP-158) but GAPIC does not page it; the Go SDK returns its response as is", m.FullName))
			mv.Paged = false
		case !mv.Paged && gp:
			return nil, fmt.Errorf("sdk: go: GAPIC pages %s but its request or response lacks AIP-158 paging fields", m.FullName)
		}
	}
	if mv.Paged {
		if m.Pagination.ItemIsMessage {
			mv.Item = m.Pagination.ItemType
		} else {
			mv.ItemGo = scalarGo(m.Pagination.ItemType)
		}
	}
	in := g.message(m.Input)
	if in == nil {
		return nil, fmt.Errorf("sdk: go: no message %s", m.Input)
	}
	for _, name := range m.Required {
		f := fieldByName(in, name)
		if f == nil {
			continue
		}
		mv.Fill = append(mv.Fill, name)
		if f.Oneof != nil && !f.Oneof.Desc.IsSynthetic() {
			continue
		}
		check := ""
		switch {
		case f.Desc.IsList() || f.Desc.IsMap():
			check = "len(params.Get" + f.GoName + "()) == 0"
		case f.Desc.Kind() == protoreflect.StringKind:
			check = "params.Get" + f.GoName + `() == ""`
		case f.Desc.Kind() == protoreflect.BytesKind:
			check = "len(params.Get" + f.GoName + "()) == 0"
		case f.Desc.Kind() == protoreflect.MessageKind:
			check = "params.Get" + f.GoName + "() == nil"
		default:
			continue // a scalar's zero value may be meant
		}
		mv.Required = append(mv.Required, requiredField{Proto: name, GoName: f.GoName, Check: check})
	}
	return mv, nil
}

func fieldByName(m *protogen.Message, name string) *protogen.Field {
	for _, f := range m.Fields {
		if string(f.Desc.Name()) == name {
			return f
		}
	}
	return nil
}

func scalarGo(kind string) string {
	switch kind {
	case "string":
		return "string"
	case "bytes":
		return "[]byte"
	case "bool":
		return "bool"
	case "int32", "sint32", "sfixed32":
		return "int32"
	case "int64", "sint64", "sfixed64":
		return "int64"
	case "uint32", "fixed32":
		return "uint32"
	case "uint64", "fixed64":
		return "uint64"
	case "float":
		return "float32"
	case "double":
		return "float64"
	case "enum":
		return "int32"
	}
	return "any"
}

// modifyView is the read-modify-write helper of an etag-guarded resource
// with standard Get and Update (AIP-154).
func (g *gen) modifyView(s *svcView) *modifyView {
	if s.Node.Resource == "" {
		return nil
	}
	r := g.api.Resource(s.Node.Resource)
	if r == nil || r.EtagField == "" || r.Message == "" {
		return nil
	}
	var get, upd *methodView
	for _, m := range s.Methods {
		switch m.M.Kind {
		case ir.KindGet:
			if m.M.NameField != "" && m.Result == r.Message {
				get = m
			}
		case ir.KindUpdate:
			if m.M.ResourceField != "" && m.M.UpdateMaskField != "" && m.Result == r.Message {
				upd = m
			}
		}
	}
	if get == nil || upd == nil {
		return nil
	}
	in := g.message(upd.Params)
	rf := fieldByName(in, upd.M.ResourceField)
	mf := fieldByName(in, upd.M.UpdateMaskField)
	if rf == nil || mf == nil {
		return nil
	}
	return &modifyView{Get: get, Update: upd, ResourceField: upd.M.ResourceField, ResourceGo: rf.GoName, MaskGo: mf.GoName, NameGo: "Name"}
}

// facade renders the root package's hand-shaped code, the option package,
// internal/request, and the tests.
func (g *gen) facade() ([]genFile, error) {
	v, err := g.view()
	if err != nil {
		return nil, err
	}
	type job struct{ tmpl, path, importPath string }
	impl := g.module + "/service"
	jobs := []job{
		{"client/doc.go.tmpl", "doc.go", g.module},
		{"client/client.go.tmpl", "service/client.go", impl},
		{"client/errors.go.tmpl", "service/errors.go", impl},
		{"client/pagination.go.tmpl", "service/pagination.go", impl},
		{"transport/option.go.tmpl", "option/option.go", g.module + "/option"},
		{"transport/request.go.tmpl", "internal/request/request.go", g.module + "/internal/request"},
		{"client/client_test.go.tmpl", "client_test.go", g.module + "_test"},
	}
	var out []genFile
	for _, j := range jobs {
		src, err := g.renderGo(j.tmpl, j.importPath, v)
		if err != nil {
			return nil, err
		}
		out = append(out, genFile{path: j.path, content: src})
	}
	for _, s := range v.Roots {
		src, err := g.renderGo("client/service.go.tmpl", impl, struct {
			*sdkView
			S *svcView
		}{v, s})
		if err != nil {
			return nil, err
		}
		out = append(out, genFile{path: s.File, content: src})
	}
	src, err := g.renderGo("transport/transport.go.tmpl", impl, v)
	if err != nil {
		return nil, err
	}
	out = append(out, genFile{path: "service/transport.go", content: src})
	aliases, err := g.aliases(out, impl)
	if err != nil {
		return nil, err
	}
	return append(out, aliases), nil
}

func (g *gen) testCases(v *sdkView) {
	for _, s := range v.All {
		for _, m := range s.Methods {
			tc := &testCase{
				Name: s.Access() + "." + m.Name, Path: m.M.GRPCPath, Access: s.Access(), Method: m.Name, Key: s.Root.Key,
				Params: m.Params, Out: m.M.OutputType, Result: m.Result != "", Paged: m.Paged, Fill: m.Fill,
			}
			if m.Paged {
				p := m.M.Pagination
				tc.ItemsField, tc.PageTokenField, tc.NextTokenField = p.ItemsField, p.PageTokenField, p.NextPageTokenField
				tc.NextTokenGo = ir.Pascal(p.NextPageTokenField)
				if out := g.message(m.Result); out != nil {
					if f := fieldByName(out, p.NextPageTokenField); f != nil {
						tc.NextTokenGo = f.GoName
					}
				}
			}
			v.Tests = append(v.Tests, tc)
			if v.First == nil && tc.Result && !tc.Paged {
				v.First = tc
			}
			if v.Paged == nil && tc.Paged {
				v.Paged = tc
			}
			if v.Required == nil && len(m.Required) > 0 {
				r := *tc
				r.Missing = m.Required[0].Proto
				if r.Paged {
					r.Paged = false
				}
				v.Required = &r
			}
		}
	}
	if v.First != nil {
		for _, tc := range v.Tests {
			if tc.Key != v.First.Key {
				v.Other = tc
				break
			}
		}
	}
	// Other is called as a plain method; a paged one returns its page.
	if v.Other != nil && v.Other.Paged {
		o := *v.Other
		o.Paged, o.Result = false, true
		v.Other = &o
	}
}
