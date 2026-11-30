// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rust

// view.go builds what the templates see from the IR: the client, its
// service tree with Rust names, each method's request and result types, the
// re-exported types, and the error reasons. Names of what librarian
// generates follow its rules (librarian's internal/sidekick/rust/codec.go).

import (
	"fmt"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/iancoleman/strcase"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/the-protobuf-project/sdk/plugin/config"
	"github.com/the-protobuf-project/sdk/plugin/ir"
)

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

var identRE = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*`)

// uses are the crate root's names (types, nested-type modules, wkt) the
// Rust expressions refer to, sorted: what a snippet imports.
func (v *view) uses(exprs ...string) []string {
	names := map[string]bool{"wkt": true}
	for _, c := range v.GoogleCrates {
		names[c.Lib] = true
	}
	for _, t := range v.Types {
		names[t.Name] = true
		if t.SDKModule != "" {
			names[t.SDKModule] = true
		}
	}
	set := map[string]bool{}
	for _, e := range exprs {
		for _, loc := range identRE.FindAllStringIndex(e, -1) {
			if loc[0] > 0 && (e[loc[0]-1] == '.' || e[loc[0]-1] == ':' || e[loc[0]-1] == '"') {
				continue
			}
			if id := e[loc[0]:loc[1]]; names[id] {
				set[id] = true
			}
		}
	}
	var out []string
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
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

// codeVariant is the Code variant of a status code name.
func codeVariant(code string) string {
	for _, c := range grpcCodes {
		if c.Code == code {
			return c.Variant
		}
	}
	return "Unknown"
}

// reasonView is one error reason.
type reasonView struct {
	Variant, Reason, Domain, Code, Description, Fix string
}

func (g *gen) view() (*view, error) {
	r, c := g.rCfg, g.api.Client
	v := &view{
		Name: g.cfg.Name, Title: g.cfg.Title, Description: strings.TrimSpace(g.cfg.Description),
		Crate: r.Crate, Lib: r.Lib(), Repository: r.Repository, Client: r.Client,
		Version: g.in.Version, RustVersion: r.RustVersion,
		Endpoint: fmt.Sprintf("%s:%d", c.Host, c.Port), TLS: c.TLS, EnvPrefix: c.EnvPrefix,
		EnvEndpoint: c.EnvPrefix + "_ENDPOINT", EnvInsecure: c.EnvPrefix + "_INSECURE",
		Auth: c.Auth, AuthHeader: c.AuthHeader, AuthEnv: c.AuthEnv,
		MaxRetries: c.MaxRetries, TimeoutMillis: int64(c.TimeoutSeconds * 1000), Codes: grpcCodes,
	}
	switch c.Auth {
	case config.AuthAPIKey:
		v.AuthMethod = "with_api_key"
	case config.AuthBearer:
		v.AuthMethod = "with_token"
	}
	for k, val := range c.Metadata {
		v.Metadata = append(v.Metadata, [2]string{strings.ToLower(k), val})
	}
	sort.Slice(v.Metadata, func(i, j int) bool { return v.Metadata[i][0] < v.Metadata[j][0] })

	// Packages: every proto package whose types are part of the API or
	// that declares a selected service.
	pkgs := map[string]*pkgView{}
	addFile := func(pkg, file string) {
		p := pkgs[pkg]
		if p == nil {
			crate := r.Crate + "-gapic-" + strings.ReplaceAll(strings.ReplaceAll(pkg, ".", "-"), "_", "-")
			p = &pkgView{Proto: pkg, Crate: crate, Lib: strings.ReplaceAll(crate, "-", "_"), Dir: "gapic/" + crate}
			pkgs[pkg] = p
			v.Packages = append(v.Packages, p)
		}
		if !contains(p.Files, file) {
			p.Files = append(p.Files, file)
		}
	}
	for _, f := range g.api.Files {
		addFile(f.Package, f.Path)
	}
	for _, s := range g.api.Services {
		addFile(s.Package, s.File)
		p := pkgs[s.Package]
		p.Services = append(p.Services, s.Proto)
		if p.DefaultHost == "" {
			p.DefaultHost = s.DefaultHost
		}
	}
	for _, p := range v.Packages {
		sort.Strings(p.Files)
		p.APIPath = path.Dir(p.Files[0])
		for _, f := range p.Files {
			if path.Dir(f) != p.APIPath {
				return nil, fmt.Errorf("sdk: rust: proto package %s spans the directories %s and %s; librarian generates one directory per crate", p.Proto, p.APIPath, path.Dir(f))
			}
		}
		if p.DefaultHost == "" {
			p.DefaultHost = c.Host
		}
	}
	sort.Slice(v.Packages, func(i, j int) bool { return v.Packages[i].Proto < v.Packages[j].Proto })
	for _, p := range v.Packages {
		for _, o := range v.Packages {
			if o != p && o.APIPath == p.APIPath {
				return nil, fmt.Errorf("sdk: rust: proto packages %s and %s share the directory %s; librarian generates one directory per crate", p.Proto, o.Proto, p.APIPath)
			}
		}
	}

	// The Google packages the API's messages use, by their crates.
	g.pkgOf = map[string]string{}
	for _, f := range g.in.Request.GetProtoFile() {
		g.indexPackage(f.GetPackage(), f.GetPackage(), f.GetMessageType(), f.GetEnumType())
	}
	usedGoogle := map[string]bool{}
	for _, m := range g.api.Messages {
		for _, f := range m.Fields {
			for _, t := range []string{f.TypeName, f.MapValue} {
				if c := googleCrateOf(g.pkgOf[t]); c != nil && !usedGoogle[c.Crate] {
					usedGoogle[c.Crate] = true
					v.GoogleCrates = append(v.GoogleCrates, c)
				}
			}
		}
	}
	sort.Slice(v.GoogleCrates, func(i, j int) bool { return v.GoogleCrates[i].Crate < v.GoogleCrates[j].Crate })
	g.v = v

	// Types.
	nested := map[string]bool{}
	for _, m := range g.api.Messages {
		if len(m.Path) > 0 {
			nested[m.Package+"."+m.Path[0]] = true
		}
	}
	for _, e := range g.api.Enums {
		if len(e.Path) > 0 {
			nested[e.Package+"."+e.Path[0]] = true
		}
	}
	for _, m := range g.api.Messages {
		if len(m.Path) > 0 || m.MapEntry {
			continue
		}
		t := &typeView{Name: m.Name, Class: rustPascal(m.ProtoName), Lib: pkgs[m.Package].Lib,
			Doc: firstSentence(m.Doc), Proto: m.FullName}
		if nested[m.FullName] {
			t.Module = rustSnake(m.ProtoName)
			t.SDKModule = rustSnake(m.Name)
		}
		v.Types = append(v.Types, t)
	}
	for _, e := range g.api.Enums {
		if len(e.Path) > 0 {
			continue
		}
		v.Types = append(v.Types, &typeView{Name: e.Name, Class: rustPascal(e.ProtoName), Lib: pkgs[e.Package].Lib,
			Enum: true, Doc: firstSentence(e.Doc), Proto: e.FullName})
	}
	sort.Slice(v.Types, func(i, j int) bool { return v.Types[i].Name < v.Types[j].Name })
	groups := map[string]*typeGroup{}
	for _, t := range v.Types {
		tg := groups[t.Lib]
		if tg == nil {
			tg = &typeGroup{Lib: t.Lib}
			groups[t.Lib] = tg
			v.TypeGroups = append(v.TypeGroups, tg)
		}
		tg.Types = append(tg.Types, t)
	}
	sort.Slice(v.TypeGroups, func(i, j int) bool { return v.TypeGroups[i].Lib < v.TypeGroups[j].Lib })

	// Services.
	var build func(s *ir.Service, root *svcView, access string) (*svcView, error)
	build = func(s *ir.Service, root *svcView, access string) (*svcView, error) {
		sv := &svcView{Node: s, Field: fieldName(s.Name), Type: s.TypeName, Key: s.Key,
			Doc: strings.TrimSpace(s.Doc), Pkg: pkgs[s.Package], GAPIC: rustPascal(s.ProtoName)}
		sv.Access = access + "." + sv.Field + "()"
		if root == nil {
			root = sv
			sv.DocFile = "docs/" + ir.Snake(s.Name) + ".md"
		}
		sv.Root = root
		root.Tree = append(root.Tree, sv)
		sv.Module = ident(ir.Snake(root.Node.Name))
		for _, m := range s.Methods {
			mv, err := g.methodView(sv, m)
			if err != nil {
				return nil, err
			}
			sv.Methods = append(sv.Methods, mv)
		}
		v.All = append(v.All, sv)
		for _, ch := range s.Children {
			cv, err := build(ch, root, sv.Access)
			if err != nil {
				return nil, err
			}
			sv.Children = append(sv.Children, cv)
		}
		return sv, nil
	}
	for _, s := range g.api.Services {
		if s.StubOnly() {
			continue // its types and GAPIC stub only
		}
		sv, err := build(s, nil, "client")
		if err != nil {
			return nil, err
		}
		v.Roots = append(v.Roots, sv)
		if !s.Hidden {
			v.Visible = append(v.Visible, sv)
		}
	}
	byName := map[string]*svcView{}
	for _, r := range v.Roots {
		byName[r.Node.Name] = r
	}
	for _, sv := range v.All {
		for _, n := range sv.Node.Nested {
			if nv := byName[n]; nv != nil {
				sv.Nested = append(sv.Nested, nv)
			}
		}
	}
	for _, sv := range v.All {
		for _, m := range sv.Methods {
			if v.SampleList == nil && m.Paged {
				v.SampleList = m
			}
			if v.Sample == nil && !m.Empty {
				v.Sample = m
			}
			if v.RequiredSample == nil && len(m.Required) > 0 {
				v.RequiredSample = m
			}
		}
	}
	var samples []string
	for _, m := range []*methodView{v.Sample, v.SampleList} {
		if m != nil {
			samples = append(samples, m.Sample)
		}
	}
	v.ReadmeTypes = v.uses(samples...)

	// Errors.
	domains := map[string]bool{}
	for _, d := range g.cfg.Errors.Domains {
		domains[d] = true
	}
	seen := map[string]bool{}
	variants := map[string]string{}
	for _, d := range g.api.Errors {
		if len(domains) > 0 && !domains[d.Domain] {
			continue
		}
		for _, rs := range d.Reasons {
			k := d.Domain + "/" + rs.Reason
			if seen[k] {
				continue
			}
			seen[k] = true
			rv := &reasonView{Variant: rs.Name, Reason: rs.Reason, Domain: d.Domain, Code: codeVariant(rs.Code),
				Description: strings.TrimSpace(rs.Description), Fix: strings.TrimSpace(rs.Fix)}
			if other, ok := variants[rv.Variant]; ok && other != rv.Reason {
				return nil, fmt.Errorf("sdk: rust: error reasons %s and %s both become ErrorReason::%s; rename one:\n    errors:\n      rename:\n        %s: <Name>", other, rv.Reason, rv.Variant, rv.Reason)
			}
			variants[rv.Variant] = rv.Reason
			v.Reasons = append(v.Reasons, rv)
		}
	}
	return v, nil
}

func (g *gen) methodView(sv *svcView, m *ir.Method) (*methodView, error) {
	in := g.api.Message(m.Input)
	if in == nil {
		return nil, fmt.Errorf("sdk: rust: %s: request %s is not an API message", m.FullName, m.Input)
	}
	mv := &methodView{M: m, S: sv, Name: methodName(m), GAPICName: rustSnake(m.RPC), Request: rustTypeName(in),
		Doc: strings.TrimSpace(m.Doc), Result: "()", Empty: true}
	path := strings.NewReplacer("client.", "", "()", "", ".", "_", "r#", "").Replace(sv.Access)
	mv.TestName = path + "_" + strings.TrimPrefix(mv.Name, "r#")
	if m.Output != "" {
		out := g.api.Message(m.Output)
		if out == nil {
			return nil, fmt.Errorf("sdk: rust: %s: response %s is not an API message", m.FullName, m.Output)
		}
		mv.Result, mv.Empty = rustTypeName(out), false
	}
	if m.HTTP != nil {
		mv.HTTP = m.HTTP.Method + " " + m.HTTP.Path
	}
	fields := map[string]*ir.Field{}
	for _, f := range in.Fields {
		fields[f.Name] = f
	}
	var setters []string
	for _, name := range m.Required {
		f := fields[name]
		if f == nil || f.Oneof != "" {
			// A nested path ("shelf.name") or a oneof member: the server
			// checks it.
			continue
		}
		mv.Required = append(mv.Required, &requiredView{Field: rustSnake(f.Name), Proto: f.Name})
		setters = append(setters, ".set_"+strings.TrimSuffix(rustSnakeNoMangling(f.Name), "_")+"("+g.sample(f, m)+")")
	}
	mv.Sample = mv.Request + "::new()" + strings.Join(setters, "")
	if p := m.Pagination; p != nil {
		mv.Paged = true
		if p.ItemIsMessage {
			im := g.api.Message(p.ItemType)
			if im == nil {
				return nil, fmt.Errorf("sdk: rust: %s: page item %s is not an API message", m.FullName, p.ItemType)
			}
			mv.Item = rustTypeName(im)
		} else {
			mv.Item = scalarType(p.ItemType)
		}
	}
	return mv, nil
}

// rustTypeName is an API message's or enum's path from the crate root:
// "Book", or "book::State" for a nested one.
func rustTypeName(m *ir.Message) string {
	if len(m.Path) == 0 {
		return m.Name
	}
	parts := []string{rustSnake(m.Name)}
	for i, p := range m.Path {
		if i < len(m.Path)-1 {
			parts = append(parts, rustSnake(p))
		} else {
			parts = append(parts, rustPascal(p))
		}
	}
	return strings.Join(parts, "::")
}

func rustEnumName(e *ir.Enum) string {
	if len(e.Path) == 0 {
		return e.Name
	}
	parts := []string{rustSnake(e.Name)}
	for i, p := range e.Path {
		if i < len(e.Path)-1 {
			parts = append(parts, rustSnake(p))
		} else {
			parts = append(parts, rustPascal(p))
		}
	}
	return strings.Join(parts, "::")
}

func scalarType(kind string) string {
	switch kind {
	case "string":
		return "String"
	case "bytes":
		return "bytes::Bytes"
	case "bool":
		return "bool"
	case "double":
		return "f64"
	case "float":
		return "f32"
	case "int32", "sint32", "sfixed32":
		return "i32"
	case "int64", "sint64", "sfixed64":
		return "i64"
	case "uint32", "fixed32":
		return "u32"
	case "uint64", "fixed64":
		return "u64"
	}
	return "i32"
}

// sample is a Rust expression for f's setter that the check before the
// call accepts: what the generated tests, examples and docs fill REQUIRED
// fields with.
func (g *gen) sample(f *ir.Field, m *ir.Method) string {
	one := func() string {
		switch f.Type {
		case "string":
			if f.Reference != nil {
				typ := f.Reference.Type
				if typ == "" {
					typ = f.Reference.ChildType
				}
				if res := g.api.Resource(typ); res != nil && len(res.Patterns) > 0 {
					pat := res.Patterns[0]
					if f.Reference.ChildType != "" {
						if i := strings.LastIndex(pat, "/"); i > 0 {
							if j := strings.LastIndex(pat[:i], "/"); j > 0 {
								pat = pat[:j]
							} else {
								pat = ""
							}
						}
					}
					if pat != "" {
						return strconv.Quote(fillPattern(pat))
					}
				}
			}
			if s, ok := ir.HTTPNames(m)[f.Name]; ok {
				return strconv.Quote(s)
			}
			if f.Name == m.NameField || f.Name == "name" {
				if res := g.api.Resource(m.Resource); res != nil && len(res.Patterns) > 0 {
					return strconv.Quote(fillPattern(res.Patterns[0]))
				}
			}
			return strconv.Quote("x")
		case "bytes":
			return `b"x".to_vec()`
		case "bool":
			return "true"
		case "double", "float":
			return "1.0"
		case "enum":
			if e := g.api.Enum(f.TypeName); e != nil {
				for _, val := range e.Values {
					if val.Number != 0 {
						return fmt.Sprintf("%s::from(%d)", rustEnumName(e), val.Number)
					}
				}
			}
			return "1"
		case "message":
			if mm := g.api.Message(f.TypeName); mm != nil {
				return rustTypeName(mm) + "::new()"
			}
			if strings.HasPrefix(f.TypeName, "google.protobuf.") {
				return "wkt::" + rustPascal(strings.TrimPrefix(f.TypeName, "google.protobuf.")) + "::default()"
			}
			if pkg := g.pkgOf[f.TypeName]; googleCrateOf(pkg) != nil {
				return googleCrateOf(pkg).Lib + "::model::" + modelPath(strings.TrimPrefix(f.TypeName, pkg+".")) + "::default()"
			}
			return "Default::default()"
		}
		return "1"
	}
	switch {
	case f.Map:
		return "std::collections::HashMap::<String, String>::new()"
	case f.Repeated:
		return "[" + one() + "]"
	}
	return one()
}

// indexPackage records the package of a file's messages and enums.
func (g *gen) indexPackage(pkg, prefix string, msgs []*descriptorpb.DescriptorProto, enums []*descriptorpb.EnumDescriptorProto) {
	for _, e := range enums {
		g.pkgOf[prefix+"."+e.GetName()] = pkg
	}
	for _, m := range msgs {
		full := prefix + "." + m.GetName()
		g.pkgOf[full] = pkg
		g.indexPackage(pkg, full, m.GetNestedType(), m.GetEnumType())
	}
}

// googleCrateOf is the published crate of a Google proto package other than
// google.protobuf (wkt), or nil.
func googleCrateOf(pkg string) *googleCrate {
	for _, c := range googleCrates {
		if pkg != "" && c.source == pkg && pkg != "google.protobuf" {
			return &googleCrate{Package: pkg, Crate: c.pkg, Lib: strings.ReplaceAll(c.pkg, "-", "_"), Proto: pkg}
		}
	}
	return nil
}

// modelPath is a type's path in a librarian model module: "Interval", or
// "date_time::TimeOffset" for a nested one.
func modelPath(rel string) string {
	parts := strings.Split(rel, ".")
	for i := range parts[:len(parts)-1] {
		parts[i] = rustSnake(parts[i])
	}
	parts[len(parts)-1] = rustPascal(parts[len(parts)-1])
	return strings.Join(parts, "::")
}

// fillPattern turns "shelves/{shelf}/books/{book}" into
// "shelves/shelf-1/books/book-1".
func fillPattern(p string) string {
	var b strings.Builder
	for {
		i := strings.IndexByte(p, '{')
		if i < 0 {
			b.WriteString(p)
			return b.String()
		}
		j := strings.IndexByte(p[i:], '}')
		if j < 0 {
			b.WriteString(p)
			return b.String()
		}
		b.WriteString(p[:i])
		name := p[i+1 : i+j]
		if k := strings.IndexByte(name, '='); k >= 0 {
			name = name[:k]
		}
		b.WriteString(strings.ReplaceAll(name, "_", "-") + "-1")
		p = p[i+j+1:]
	}
}

// firstSentence is a comment's first sentence, on one line.
func firstSentence(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "\n\n"); i >= 0 {
		s = s[:i]
	}
	s = strings.Join(strings.Fields(s), " ")
	if i := strings.Index(s, ". "); i >= 0 {
		s = s[:i+1]
	}
	return s
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

// librarian's naming (internal/sidekick/rust/codec.go: toSnake, toPascal,
// escapeKeyword), so the facade names what librarian generates.

func rustSnake(s string) string { return librarianEscape(rustSnakeNoMangling(s)) }

func rustSnakeNoMangling(s string) string {
	if strings.ToLower(s) == s {
		return s
	}
	return strcase.ToSnake(s)
}

func rustPascal(s string) string {
	if s == "" {
		return ""
	}
	if strings.ToUpper(s) == s {
		return librarianEscape(strcase.ToCamel(s))
	}
	if unicode.IsUpper([]rune(s)[0]) && !strings.ContainsRune(s, '_') {
		return librarianEscape(s)
	}
	return librarianEscape(strcase.ToCamel(s))
}

func librarianEscape(s string) string {
	switch s {
	case "_", "crate", "self", "super", "Self":
		return s + "_"
	}
	if s != "" && unicode.IsNumber([]rune(s)[0]) {
		return "_" + s
	}
	if keywords[s] {
		return "r#" + s
	}
	return s
}
