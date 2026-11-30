// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package python

// view.go builds what the templates see from the IR: the client, its
// service tree with Python names, each method's keyword arguments with type
// hints, the exported types, and the error reasons.

import (
	"fmt"
	"path"
	"sort"
	"strconv"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/config"
	"github.com/the-protobuf-project/sdk/plugin/ir"
)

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

func (g *gen) view() (*view, error) {
	py, c := g.pyCfg, g.api.Client
	v := &view{
		Name: g.cfg.Name, Title: g.cfg.Title, Description: strings.TrimSpace(g.cfg.Description),
		Module: py.Module, Dist: py.Package, Repository: py.Repository,
		Client: py.Client, AsyncClient: "Async" + py.Client, ErrorBase: py.Client + "Error",
		Version: g.in.Version, PythonVersion: py.PythonVersion,
		Endpoint: fmt.Sprintf("%s:%d", c.Host, c.Port), TLS: c.TLS, EnvPrefix: c.EnvPrefix,
		EnvEndpoint: c.EnvPrefix + "_ENDPOINT", EnvInsecure: c.EnvPrefix + "_INSECURE", EnvCAFile: c.EnvPrefix + "_CA_FILE",
		Auth: c.Auth, AuthHeader: c.AuthHeader, AuthEnv: c.AuthEnv,
		MaxRetries: c.MaxRetries, Timeout: "None", Codes: grpcCodes,
		Sentinel: g.cfg.Errors.SentinelsEnabled(),
	}
	v.PyTarget = "py" + strings.ReplaceAll(py.PythonVersion, ".", "")
	minor, _ := strconv.Atoi(strings.TrimPrefix(py.PythonVersion, "3."))
	for m := minor; m <= 13; m++ {
		v.PythonVersions = append(v.PythonVersions, fmt.Sprintf("3.%d", m))
	}
	if len(v.PythonVersions) == 0 {
		v.PythonVersions = []string{py.PythonVersion}
	}
	switch c.Auth {
	case config.AuthAPIKey:
		v.AuthParam = "api_key"
	case config.AuthBearer:
		v.AuthParam = "token"
	}
	if c.TimeoutSeconds > 0 {
		v.Timeout = strconv.FormatFloat(c.TimeoutSeconds, 'f', -1, 64)
		if !strings.Contains(v.Timeout, ".") {
			v.Timeout += ".0"
		}
	}
	for k, val := range c.Metadata {
		v.Metadata = append(v.Metadata, [2]string{k, val})
	}
	sort.Slice(v.Metadata, func(i, j int) bool { return v.Metadata[i][0] < v.Metadata[j][0] })

	// Packages: every proto package whose types are part of the API or
	// that declares a selected service, in file order.
	pkgs := map[string]*pkgView{}
	addFile := func(pkg, file string) {
		p := pkgs[pkg]
		if p == nil {
			gm := gapicModule(pkg)
			p = &pkgView{Proto: pkg, GAPIC: gm, Import: py.Module + "._gapic." + gm,
				Dir: "src/" + py.Module + "/_gapic/" + strings.ReplaceAll(gm, ".", "/")}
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
	}
	for _, p := range v.Packages {
		sort.Strings(p.Files)
	}
	sort.Slice(v.Packages, func(i, j int) bool { return v.Packages[i].Proto < v.Packages[j].Proto })

	// Types.
	for _, m := range g.api.Messages {
		if len(m.Path) > 0 || m.MapEntry {
			continue
		}
		v.Types = append(v.Types, &typeView{Name: m.Name, Class: m.ProtoName, From: "._gapic." + gapicModule(m.Package) + ".types",
			Doc: firstSentence(m.Doc), Proto: m.FullName, Rename: m.Name != m.ProtoName})
	}
	for _, e := range g.api.Enums {
		if len(e.Path) > 0 {
			continue
		}
		v.Types = append(v.Types, &typeView{Name: e.Name, Class: e.ProtoName, From: "._gapic." + gapicModule(e.Package) + ".types",
			Enum: true, Doc: firstSentence(e.Doc), Proto: e.FullName, Rename: e.Name != e.ProtoName})
	}
	sort.Slice(v.Types, func(i, j int) bool { return v.Types[i].Name < v.Types[j].Name })
	groups := map[string]*typeGroup{}
	for _, t := range v.Types {
		tg := groups[t.From]
		if tg == nil {
			tg = &typeGroup{From: t.From}
			groups[t.From] = tg
			v.TypeGroups = append(v.TypeGroups, tg)
		}
		if t.Rename {
			tg.Renamed = append(tg.Renamed, t)
		} else {
			tg.Plain = append(tg.Plain, t.Class)
		}
	}
	sort.Slice(v.TypeGroups, func(i, j int) bool { return v.TypeGroups[i].From < v.TypeGroups[j].From })

	// Services.
	byName := map[string]*svcView{}
	var build func(s *ir.Service, root *svcView, access string) (*svcView, error)
	build = func(s *ir.Service, root *svcView, access string) (*svcView, error) {
		sv := &svcView{Node: s, Attr: attrName(s.Name), Class: s.TypeName, AsyncClass: "Async" + s.TypeName,
			Key: s.Key, Doc: strings.TrimSpace(s.Doc), Pkg: pkgs[s.Package]}
		sv.Access = access + "." + sv.Attr
		if root == nil {
			root = sv
			sv.Module = ident(ir.Snake(s.Name))
			sv.DocFile = "docs/" + ir.Snake(s.Name) + ".md"
		}
		sv.Root = root
		sv.Module = root.Module
		sv.GAPICModule = gapicSnake(s.ProtoName)
		sv.GAPICClient = s.ProtoName + "Client"
		sv.GAPICAsync = s.ProtoName + "AsyncClient"
		sv.Transport = s.ProtoName + "GrpcTransport"
		sv.AsyncTransport = s.ProtoName + "GrpcAsyncIOTransport"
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
			continue // its types and GAPIC transport only
		}
		sv, err := build(s, nil, "client")
		if err != nil {
			return nil, err
		}
		v.Roots = append(v.Roots, sv)
		byName[s.Name] = sv
		if !s.Hidden {
			v.Visible = append(v.Visible, sv)
		}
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
			if v.Sample == nil && m.Result != "" {
				v.Sample = m
			}
		}
	}

	// Errors.
	domains := map[string]bool{}
	for _, d := range g.cfg.Errors.Domains {
		domains[d] = true
	}
	seen := map[string]bool{}
	for _, d := range g.api.Errors {
		if len(domains) > 0 && !domains[d.Domain] {
			continue
		}
		if !contains(v.Domains, d.Domain) {
			v.Domains = append(v.Domains, d.Domain)
		}
		for _, r := range d.Reasons {
			k := d.Domain + "/" + r.Reason
			if seen[k] {
				continue
			}
			seen[k] = true
			v.Reasons = append(v.Reasons, &reasonView{Const: ir.ScreamingSnake(r.Name), Reason: r.Reason, Domain: d.Domain,
				Code: r.Code, Description: strings.TrimSpace(r.Description), Fix: strings.TrimSpace(r.Fix)})
		}
	}
	consts := map[string]string{}
	for _, r := range v.Reasons {
		if other, ok := consts[r.Const]; ok && other != r.Reason {
			return nil, fmt.Errorf("sdk: python: error reasons %s and %s both become ErrorReason.%s; rename one:\n    errors:\n      rename:\n        %s: <Name>", other, r.Reason, r.Const, r.Reason)
		}
		consts[r.Const] = r.Reason
	}
	return v, nil
}

func (g *gen) methodView(sv *svcView, m *ir.Method) (*methodView, error) {
	in := g.api.Message(m.Input)
	if in == nil {
		return nil, fmt.Errorf("sdk: python: %s: request %s is not an API message", m.FullName, m.Input)
	}
	mv := &methodView{M: m, S: sv, Name: methodName(m), GAPICName: gapicSnake(m.RPC), Request: pyTypeName(in),
		Required: m.Required, Doc: strings.TrimSpace(m.Doc)}
	if m.Output != "" {
		out := g.api.Message(m.Output)
		if out == nil {
			return nil, fmt.Errorf("sdk: python: %s: response %s is not an API message", m.FullName, m.Output)
		}
		mv.Result = pyTypeName(out)
	}
	if m.HTTP != nil {
		mv.HTTP = m.HTTP.Method + " " + m.HTTP.Path
	}
	required := map[string]bool{}
	for _, r := range m.Required {
		required[r] = true
	}
	taken := map[string]bool{"request": true, "timeout": true, "max_retries": true, "metadata": true, "self": true}
	for _, f := range in.Fields {
		hint, err := g.fieldHint(f)
		if err != nil {
			return nil, fmt.Errorf("sdk: python: %s: %w", m.FullName, err)
		}
		attr := fieldAttr(f.Name)
		arg := ident(attr)
		if taken[arg] {
			arg += "_"
		}
		taken[arg] = true
		mv.Params = append(mv.Params, &paramView{Arg: arg, Attr: attr, Proto: f.Name, Hint: hint, Required: required[f.Name],
			Doc: firstSentence(f.Doc), Sample: g.sample(f, m)})
	}
	var sargs []string
	for _, p := range mv.Params {
		if p.Required {
			sargs = append(sargs, p.Arg+"="+p.Sample)
		}
	}
	mv.SampleArgs = strings.Join(sargs, ", ")
	mv.SampleArgList = sargs
	if p := m.Pagination; p != nil {
		mv.Paged = true
		mv.ItemsAttr = fieldAttr(p.ItemsField)
		mv.TokenAttr = fieldAttr(p.PageTokenField)
		mv.NextAttr = fieldAttr(p.NextPageTokenField)
		if p.ItemIsMessage {
			if im := g.api.Message(p.ItemType); im != nil {
				mv.Item = pyTypeName(im)
				mv.ItemSample = mv.Item + "()"
			} else {
				mv.Item = "Any"
			}
		} else {
			mv.Item = scalarHint(p.ItemType)
			mv.ItemSample = map[string]string{"str": `"x"`, "int": "1", "float": "1.0", "bool": "True", "bytes": `b"x"`}[mv.Item]
		}
	}
	return mv, nil
}

// pyTypeName is an API message's or enum's Python name from the package
// root: "Book", or "Book.State" for a nested one.
func pyTypeName(m *ir.Message) string { return strings.Join(append([]string{m.Name}, m.Path...), ".") }

func pyEnumName(e *ir.Enum) string { return strings.Join(append([]string{e.Name}, e.Path...), ".") }

func scalarHint(kind string) string {
	switch kind {
	case "string":
		return "str"
	case "bytes":
		return "bytes"
	case "bool":
		return "bool"
	case "double", "float":
		return "float"
	case "int32", "int64", "uint32", "uint64", "sint32", "sint64", "fixed32", "fixed64", "sfixed32", "sfixed64":
		return "int"
	}
	return "Any"
}

// wkt are the hints of the well-known types proto-plus marshals to Python
// values.
var wkt = map[string]string{
	"google.protobuf.Timestamp":   "datetime.datetime | google.protobuf.timestamp_pb2.Timestamp",
	"google.protobuf.Duration":    "datetime.timedelta | google.protobuf.duration_pb2.Duration",
	"google.protobuf.Struct":      "Mapping[str, Any] | google.protobuf.struct_pb2.Struct",
	"google.protobuf.Value":       "Any",
	"google.protobuf.ListValue":   "Sequence[Any] | google.protobuf.struct_pb2.ListValue",
	"google.protobuf.BoolValue":   "bool",
	"google.protobuf.StringValue": "str",
	"google.protobuf.BytesValue":  "bytes",
	"google.protobuf.DoubleValue": "float",
	"google.protobuf.FloatValue":  "float",
	"google.protobuf.Int32Value":  "int",
	"google.protobuf.Int64Value":  "int",
	"google.protobuf.UInt32Value": "int",
	"google.protobuf.UInt64Value": "int",
}

// typeHint is the hint of one value of a message or enum type full.
func (g *gen) typeHint(kind, full string) (string, error) {
	switch kind {
	case "message":
		if m := g.api.Message(full); m != nil {
			return pyTypeName(m), nil
		}
		if h, ok := wkt[full]; ok {
			return h, nil
		}
		return g.pb2Name(full)
	case "enum":
		if e := g.api.Enum(full); e != nil {
			return pyEnumName(e), nil
		}
		return "int", nil
	}
	return scalarHint(kind), nil
}

// pb2Name is the dotted name of a type outside the API in its protoc
// _pb2 module: google.type.Date is google.type.date_pb2.Date.
func (g *gen) pb2Name(full string) (string, error) {
	d, ok := g.protoFiles[full]
	if !ok {
		return "", fmt.Errorf("type %s is in no file of the request", full)
	}
	mod := strings.TrimSuffix(d.file, ".proto")
	mod = strings.ReplaceAll(path.Dir(mod), "/", ".") + "." + path.Base(mod) + "_pb2"
	return mod + "." + strings.TrimPrefix(full, d.pkg+"."), nil
}

func (g *gen) fieldHint(f *ir.Field) (string, error) {
	if f.Map {
		k := scalarHint(f.MapKey)
		val, err := g.mapValueHint(f.MapValue)
		if err != nil {
			return "", err
		}
		return "Mapping[" + k + ", " + val + "]", nil
	}
	h, err := g.typeHint(f.Type, f.TypeName)
	if err != nil {
		return "", err
	}
	if f.Repeated {
		return "Sequence[" + h + "]", nil
	}
	return h, nil
}

func (g *gen) mapValueHint(v string) (string, error) {
	if !strings.Contains(v, ".") {
		return scalarHint(v), nil
	}
	if g.api.Enum(v) != nil {
		return g.typeHint("enum", v)
	}
	if _, ok := g.protoFiles[v]; ok && g.api.Message(v) == nil && g.api.Enum(v) == nil {
		// An enum or message outside the API.
		if _, isWKT := wkt[v]; !isWKT {
			if h, err := g.pb2Name(v); err == nil {
				return h, nil
			}
		}
	}
	return g.typeHint("message", v)
}

// sample is a Python literal for f that a fake server accepts: what the
// generated tests and docs fill REQUIRED fields with.
func (g *gen) sample(f *ir.Field, m *ir.Method) string {
	one := func() string {
		switch f.Type {
		case "string":
			if f.Reference != nil {
				typ := f.Reference.Type
				if typ == "" {
					typ = f.Reference.ChildType
				}
				if r := g.api.Resource(typ); r != nil && len(r.Patterns) > 0 {
					pat := r.Patterns[0]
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
				if r := g.api.Resource(m.Resource); r != nil && len(r.Patterns) > 0 {
					return strconv.Quote(fillPattern(r.Patterns[0]))
				}
			}
			return strconv.Quote("x")
		case "bytes":
			return `b"x"`
		case "bool":
			return "True"
		case "double", "float":
			return "1.0"
		case "enum":
			if e := g.api.Enum(f.TypeName); e != nil {
				for _, val := range e.Values {
					if val.Number != 0 {
						return pyEnumName(e) + "." + val.Name
					}
				}
				return pyEnumName(e) + "(0)"
			}
			return "1"
		case "message":
			if mm := g.api.Message(f.TypeName); mm != nil {
				return pyTypeName(mm) + "()"
			}
			switch f.TypeName {
			case "google.protobuf.Timestamp":
				return "datetime.datetime(2026, 1, 1, tzinfo=datetime.timezone.utc)"
			case "google.protobuf.Duration":
				return "datetime.timedelta(seconds=1)"
			}
			if h, ok := wkt[f.TypeName]; ok {
				switch h {
				case "bool":
					return "True"
				case "str":
					return `"x"`
				case "bytes":
					return `b"x"`
				case "float":
					return "1.0"
				case "int":
					return "1"
				}
				return "{}"
			}
			if n, err := g.pb2Name(f.TypeName); err == nil {
				return n + "()"
			}
			return "None"
		}
		return "1"
	}
	switch {
	case f.Map:
		return "{}"
	case f.Repeated:
		return "[" + one() + "]"
	}
	return one()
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
