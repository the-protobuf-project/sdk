// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

// repo.go renders everything around the code: go.mod, README.md,
// docs/<service>.md, examples, CHANGELOG.md, LICENSE, NOTICE, the GitHub
// workflows, and api/ (what the repository regenerates itself from).

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/sdk/plugin/backend/pipeline"
	"github.com/the-protobuf-project/sdk/plugin/config"
	"github.com/the-protobuf-project/sdk/plugin/ir"
	"github.com/the-protobuf-project/sdk/plugin/license"
)

// defaultDeps are go.mod's requirements; go mod tidy settles the rest.
var defaultDeps = map[string]string{
	"github.com/googleapis/gax-go/v2":           "v2.27.0",
	resourceNamesModule:                         "v0.0.0-20260616190751-3e187a5d3da5",
	"google.golang.org/api":                     "v0.308.0",
	"google.golang.org/genproto/googleapis/rpc": "v0.0.0-20261019180522-ce908d29299b",
	"google.golang.org/grpc":                    "v1.84.0",
	"google.golang.org/protobuf":                "v1.36.12",
}

// repoView is what the repository templates see.
type repoView struct {
	*sdkView
	Version        string
	Copyright      string
	SPDX           string
	Notice         bool
	Docs           docsView
	Recipes        []recipeView
	Deps           [][2]string
	GAPICVer       string
	Plugin         string
	Event          string
	Schedule       string
	Lint           string
	ProxyPath      string
	Changelog      bool
	Examples       []exampleView
	CustomExamples []string
	ReadmeTitle    string
	Intro          string
	Footer         string
	Input          string
	References     []config.Reference
	CustomDir      string
	HasModify      bool
	Layers         string
	ResourceMap    string
	Services       []*serviceDoc
	// The workflows' parts shared by every language (package pipeline).
	SandboxJob, SandboxDependabot, VersionJob, Triggers, NotesStep string
}

type docsView struct{ Resources bool }

type recipeView struct{ Title, Body string }

type exampleView struct {
	Dir, Svc, Field, Access string
	Kind                    string // "list", "get", "none"
	Method                  string
	Params                  string // Go type
	Flags                   []exampleFlag
	ItemHasName             bool
}

type exampleFlag struct{ Name, GoName, Help string }

// serviceDoc is one service node for README and docs/.
type serviceDoc struct {
	S       *svcView
	Diagram string
	Methods []*methodDoc
	Kids    []*serviceDoc
}

type methodDoc struct {
	M         *methodView
	Signature string
	Fields    []fieldDoc
	Result    string
	Snippet   string
}

type fieldDoc struct{ Name, GoName, Type, Required, Doc string }

func (g *gen) repo() ([]genFile, error) {
	v, err := g.view()
	if err != nil {
		return nil, err
	}
	rv := &repoView{
		sdkView: v, Version: g.in.Version, Copyright: g.cfg.License.Copyright, SPDX: g.cfg.License.SPDX,
		Notice: g.cfg.License.Notice, Docs: docsView{Resources: g.cfg.Docs.ResourcesEnabled()},
		GAPICVer: g.goCfg.GAPIC.Version, Event: g.cfg.Publish.Regenerate.Event, Schedule: g.cfg.Publish.Regenerate.Schedule,
		Lint: g.goCfg.Lint, ProxyPath: escapeModulePath(g.module),
		Changelog:   g.cfg.Publish.Changelog == nil || *g.cfg.Publish.Changelog,
		ReadmeTitle: g.cfg.Docs.Title, Intro: strings.TrimSpace(g.cfg.Docs.Intro), Footer: strings.TrimSpace(g.cfg.Docs.Footer),
		Input: g.cfg.Source.Input, References: g.cfg.Source.References, CustomDir: g.goCfg.CustomFiles,
	}
	rv.Layers, rv.ResourceMap = g.layersDiagram(v), g.resourceDiagram(v)
	if rv.ReadmeTitle == "" {
		rv.ReadmeTitle = g.cfg.Title + " Go SDK"
	}
	for _, r := range g.cfg.Docs.Recipes {
		if !r.For("go") {
			continue
		}
		rv.Recipes = append(rv.Recipes, recipeView{Title: r.Title, Body: strings.TrimSpace(r.Body)})
	}
	rv.Plugin = g.cfg.Source.Plugin
	if rv.Plugin == "" {
		ver := "latest"
		if g.in.Version != "dev" && g.in.Version != "" {
			ver = "v" + g.in.Version
		}
		rv.Plugin = "github.com/the-protobuf-project/sdk/plugin/cmd/protoc-gen-sdk@" + ver
	}
	deps := map[string]string{}
	for k, val := range defaultDeps {
		deps[k] = val
	}
	for k, val := range g.goCfg.Dependencies {
		deps[k] = val
	}
	for k, val := range deps {
		rv.Deps = append(rv.Deps, [2]string{k, val})
	}
	sort.Slice(rv.Deps, func(i, j int) bool { return rv.Deps[i][0] < rv.Deps[j][0] })
	for _, s := range v.All {
		if s.Modify != nil {
			rv.HasModify = true
		}
	}
	for _, s := range v.Roots {
		sd, err := g.serviceDoc(s)
		if err != nil {
			return nil, err
		}
		rv.Services = append(rv.Services, sd)
	}
	if g.goCfg.ExamplesEnabled() {
		rv.Examples = g.exampleViews(v)
	}
	if g.goCfg.CustomFiles != "" {
		files, err := readTree(g.cfg.Dir, g.goCfg.CustomFiles)
		if err != nil {
			return nil, err
		}
		seen := map[string]bool{}
		for _, f := range files {
			if dir, ok := strings.CutPrefix(filepath.ToSlash(filepath.Dir(f.rel)), "examples/"); ok && !strings.Contains(dir, "/") && strings.HasSuffix(f.rel, ".go") && !seen[dir] {
				seen[dir] = true
				rv.CustomExamples = append(rv.CustomExamples, dir)
			}
		}
		sort.Strings(rv.CustomExamples)
		// A custom example of a service's directory replaces its skeleton.
		var kept []exampleView
		for _, ex := range rv.Examples {
			if !contains(rv.CustomExamples, ex.Dir) {
				kept = append(kept, ex)
			}
		}
		rv.Examples = kept
	}

	rv.SandboxJob = pipeline.Sandbox(g.cfg.Publish.Sandbox, `      - uses: actions/setup-go@v7
        with:
          go-version-file: go.mod
          cache: true
`, `for d in examples/*/; do
  [ -d "$d" ] || continue
  echo "== $d"
  go run "./$d"
done`)
	rv.SandboxDependabot = pipeline.Dependabot(g.cfg.Publish.Sandbox)
	rv.VersionJob = pipeline.Version([]string{"go.mod", "go.sum"})
	rv.Triggers, rv.NotesStep = pipeline.Triggers, pipeline.Notes

	var out []genFile
	extra, err := pipeline.Files(g.cfg)
	if err != nil {
		return nil, err
	}
	extra[pipeline.RegeneratePath] = pipeline.Regenerate("go", g.in.Version, rv.Event, rv.Schedule)
	for _, p := range pipeline.Paths(extra) {
		out = append(out, genFile{path: p, content: extra[p]})
	}
	text := []struct{ tmpl, path string }{
		{"repo/go.mod.tmpl", "go.mod"},
		{"repo/README.md.tmpl", "README.md"},
		{"repo/gitignore.tmpl", ".gitignore"},
		{"ci/ci.yaml.tmpl", ".github/workflows/ci.yaml"},
		{"ci/release.yaml.tmpl", ".github/workflows/release.yaml"},
		{"ci/dependabot.yaml.tmpl", ".github/dependabot.yaml"},
		{"repo/golangci.yaml.tmpl", ".golangci.yaml"},
		{"ci/buf.gen.yaml.tmpl", "api/buf.gen.yaml"},
		{"ci/generate.sh.tmpl", "scripts/generate.sh"},
		{"repo/CONTRIBUTING.md.tmpl", "CONTRIBUTING.md"},
	}
	if rv.Changelog {
		text = append(text, struct{ tmpl, path string }{"repo/CHANGELOG.md.tmpl", "CHANGELOG.md"})
	}
	if rv.Notice {
		text = append(text, struct{ tmpl, path string }{"repo/NOTICE.tmpl", "NOTICE"})
	}
	for _, t := range text {
		b, err := g.renderText(t.tmpl, rv)
		if err != nil {
			return nil, err
		}
		out = append(out, genFile{path: t.path, content: b})
	}
	if rv.Docs.Resources {
		for _, sd := range rv.Services {
			b, err := g.renderText("repo/service.md.tmpl", struct {
				*repoView
				D *serviceDoc
			}{rv, sd})
			if err != nil {
				return nil, err
			}
			out = append(out, genFile{path: sd.S.DocFile, content: b})
		}
	}
	for _, ex := range rv.Examples {
		b, err := g.renderGo("examples/example.go.tmpl", g.module+"/examples/"+ex.Dir, struct {
			*repoView
			E exampleView
		}{rv, ex})
		if err != nil {
			return nil, err
		}
		out = append(out, genFile{path: "examples/" + ex.Dir + "/main.go", content: b})
	}
	lic, err := g.licenseText()
	if err != nil {
		return nil, err
	}
	out = append(out, genFile{path: "LICENSE", content: lic})
	// api/ holds generation inputs, custom Go files among them; a module of
	// its own keeps the root module's go build ./... out of it.
	out = append(out, genFile{path: "api/go.mod", content: []byte("// The generation inputs of " + g.module + ", not a module anyone builds:\n// it exists so the root module's ./... leaves api/ out.\nmodule " + g.module + "/api\n\ngo " + g.goCfg.GoVersion + "\n")})
	// api/: sdk.yaml, for regeneration (api/buf.gen.yaml is a template).
	out = append(out, genFile{path: "api/sdk.yaml", content: g.cfg.Raw})
	out = append(out, genFile{path: "api/.gitignore", content: []byte("# Reference images, rebuilt by scripts/generate.sh.\n*.binpb\n")})
	if sc := g.goCfg.GAPIC.ServiceConfig; sc != "" && !filepath.IsAbs(sc) {
		b, err := os.ReadFile(filepath.Join(g.cfg.Dir, sc))
		if err != nil {
			return nil, fmt.Errorf("sdk: languages.go.gapic.service_config: %w", err)
		}
		out = append(out, genFile{path: "api/" + filepath.ToSlash(filepath.Clean(sc)), content: b})
	}
	return out, nil
}

func (g *gen) licenseText() ([]byte, error) {
	l := g.cfg.License
	if l.File != "" {
		return os.ReadFile(filepath.Join(g.cfg.Dir, l.File))
	}
	t, ok := license.Text(l.SPDX, l.Copyright)
	if !ok {
		return nil, fmt.Errorf("sdk: license: no built-in text for %s; set license.file", l.SPDX)
	}
	return []byte(t), nil
}

// escapeModulePath is the module proxy's case encoding of a module path.
func escapeModulePath(p string) string {
	var b strings.Builder
	for _, r := range p {
		if unicode.IsUpper(r) {
			b.WriteRune('!')
			b.WriteRune(unicode.ToLower(r))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func (g *gen) serviceDoc(s *svcView) (*serviceDoc, error) {
	sd := &serviceDoc{S: s, Diagram: g.serviceDiagram(s)}
	for _, m := range s.Methods {
		md := &methodDoc{M: m}
		params, _ := g.goName(m.Params)
		res := "error"
		if m.Result != "" {
			r, _ := g.goName(m.Result)
			res = "(*" + r + ", error)"
			md.Result = r
		}
		md.Signature = fmt.Sprintf("func (s *%s) %s(ctx context.Context, params *%s, opts ...option.RequestOption) %s", s.Type, m.Name, params, res)
		if len(md.Signature) > 100 {
			// One parameter per line, as gofmt keeps a wrapped signature.
			md.Signature = fmt.Sprintf("func (s *%s) %s(\n\tctx context.Context,\n\tparams *%s,\n\topts ...option.RequestOption,\n) %s", s.Type, m.Name, params, res)
		}
		in := g.message(m.Params)
		required := map[string]bool{}
		for _, f := range m.M.Required {
			required[f] = true
		}
		if in != nil {
			for _, f := range in.Fields {
				req := ""
				if required[string(f.Desc.Name())] {
					req = "yes"
				}
				md.Fields = append(md.Fields, fieldDoc{
					Name: string(f.Desc.Name()), GoName: f.GoName, Type: g.fieldGoType(f), Required: req,
					Doc: firstSentence(strings.TrimSpace(f.Comments.Leading.String())),
				})
			}
		}
		md.Snippet = g.snippet(s, m)
		sd.Methods = append(sd.Methods, md)
	}
	for _, c := range s.Children {
		kd, err := g.serviceDoc(c)
		if err != nil {
			return nil, err
		}
		sd.Kids = append(sd.Kids, kd)
	}
	return sd, nil
}

// snippet is a short call of m for the README: every required field set
// to a value of its type, the error handled.
func (g *gen) snippet(s *svcView, m *methodView) string {
	params, _ := g.goName(m.Params)
	body := g.literal(g.message(m.Params), m.Fill, 0, httpNames(m.M))
	call := fmt.Sprintf("client.%s.%s(ctx, &%s%s)", s.Access(), m.Name, params, body)
	switch {
	case m.Paged:
		item := "item"
		if m.Item != "" {
			if t, ok := g.goName(m.Item); ok {
				item = lowerFirst(t[strings.LastIndex(t, ".")+1:])
			}
		}
		return fmt.Sprintf("for %s, err := range client.%s.%sAutoPaging(ctx, &%s%s).All() {\n\tif err != nil {\n\t\treturn err\n\t}\n\tfmt.Println(%s.String())\n}",
			item, s.Access(), m.Name, params, body, item)
	case m.Result == "":
		return "if err := " + call + "; err != nil {\n\treturn err\n}"
	default:
		r, _ := g.goName(m.Result)
		v := lowerFirst(r[strings.LastIndex(r, ".")+1:])
		return v + ", err := " + call + "\nif err != nil {\n\treturn err\n}\nfmt.Println(" + v + ".String())"
	}
}

// literal is the body of a composite literal of msg setting fields (or,
// when fields is nil, msg's own REQUIRED fields), indented for depth. names
// are example values of string fields, by field name.
func (g *gen) literal(msg *protogen.Message, fields []string, depth int, names map[string]string) string {
	if msg == nil {
		return "{}"
	}
	if fields == nil {
		if im := g.api.Message(string(msg.Desc.FullName())); im != nil {
			for _, f := range im.Fields {
				if hasBehavior(f, "REQUIRED") && !hasBehavior(f, "OUTPUT_ONLY") {
					fields = append(fields, f.Name)
				}
			}
		}
	}
	ind := strings.Repeat("\t", depth+1)
	var lines []string
	for _, name := range fields {
		f := fieldByName(msg, name)
		if f == nil {
			continue
		}
		v, ok := names[name]
		if ok && f.Desc.Kind() == protoreflect.StringKind && !f.Desc.IsList() {
			v = `"` + v + `"`
		} else {
			v = g.placeholder(f, depth+1)
		}
		lines = append(lines, fmt.Sprintf("%s%s: %s,", ind, f.GoName, v))
	}
	if len(lines) == 0 {
		return "{}"
	}
	return "{\n" + strings.Join(lines, "\n") + "\n" + strings.Repeat("\t", depth) + "}"
}

func hasBehavior(f *ir.Field, b string) bool {
	for _, x := range f.Behaviors {
		if x == b {
			return true
		}
	}
	return false
}

// wellKnown are values for the well-known and common Google types.
var wellKnown = map[string]string{
	"google.protobuf.Timestamp": "timestamppb.Now()",
	"google.protobuf.Duration":  "durationpb.New(30 * time.Minute)",
	"google.protobuf.Struct":    `structpb.NewStringValue("value").GetStructValue()`,
	"google.protobuf.Value":     `structpb.NewStringValue("value")`,
	"google.type.Interval":      "&interval.Interval{StartTime: timestamppb.Now(), EndTime: timestamppb.New(time.Now().Add(time.Hour))}",
	"google.type.Date":          "&date.Date{Year: 2026, Month: 1, Day: 31}",
	"google.type.TimeZone":      `&datetime.TimeZone{Id: "Europe/London"}`,
}

// placeholder is an example value of a field for snippets.
func (g *gen) placeholder(f *protogen.Field, depth int) string {
	switch {
	case f.Desc.IsMap():
		k, v := f.Message.Fields[0], f.Message.Fields[1]
		return g.fieldGoType(f) + "{" + g.scalar(k, "key") + ": " + g.elem(v, depth) + "}"
	case f.Desc.IsList():
		if f.Desc.Kind() == protoreflect.MessageKind {
			return g.fieldGoType(f) + "{" + strings.TrimPrefix(g.elem(f, depth), "&"+strings.TrimPrefix(strings.TrimPrefix(g.fieldGoType(f), "[]"), "*")) + "}"
		}
		return g.fieldGoType(f) + "{" + g.elem(f, depth) + "}"
	}
	return g.elem(f, depth)
}

// elem is a value of one element of f.
func (g *gen) elem(f *protogen.Field, depth int) string {
	switch f.Desc.Kind() {
	case protoreflect.MessageKind, protoreflect.GroupKind:
		if v, ok := wellKnown[string(f.Message.Desc.FullName())]; ok {
			return v
		}
		if f.Message.Desc.FullName() == "google.protobuf.FieldMask" {
			return `&fieldmaskpb.FieldMask{Paths: []string{"display_name"}}`
		}
		t := "&" + g.qualified(f.Message.GoIdent)
		if depth > 2 {
			return t + "{}"
		}
		return t + g.literal(f.Message, nil, depth, nil)
	case protoreflect.EnumKind:
		for _, v := range f.Enum.Values {
			if v.Desc.Number() != 0 {
				return g.qualified(v.GoIdent)
			}
		}
		return g.qualified(f.Enum.Values[0].GoIdent)
	}
	return g.scalar(f, kebab(string(f.Desc.Name())))
}

// scalar is a value of a scalar field; text is what a string holds when the
// field names no resource.
func (g *gen) scalar(f *protogen.Field, text string) string {
	switch f.Desc.Kind() {
	case protoreflect.StringKind:
		if p := g.examplePattern(f); p != "" {
			return `"` + p + `"`
		}
		return `"` + text + `"`
	case protoreflect.BoolKind:
		return "true"
	case protoreflect.BytesKind:
		return `[]byte("` + text + `")`
	case protoreflect.FloatKind, protoreflect.DoubleKind:
		return "1.5"
	}
	return "1"
}

// kebab is a proto field name as example text: "display_name" is
// "display-name", "hold_id" is "my-hold".
func kebab(name string) string {
	if strings.HasSuffix(name, "_id") {
		return "my-" + strings.ReplaceAll(strings.TrimSuffix(name, "_id"), "_", "-")
	}
	return strings.ReplaceAll(name, "_", "-")
}

var pathVariable = regexp.MustCompile(`\{([a-z0-9_.]+)=([^}]+)\}`)

// httpNames are example values of the fields m's HTTP binding captures,
// from the binding's patterns: {parent=organizationalUnits/*} is
// "organizationalUnits/my-organizational-unit".
func httpNames(m *ir.Method) map[string]string {
	if m == nil || m.HTTP == nil {
		return nil
	}
	out := map[string]string{}
	for _, v := range pathVariable.FindAllStringSubmatch(m.HTTP.Path, -1) {
		segs := strings.Split(v[2], "/")
		for i, s := range segs {
			switch {
			case s == "**":
				segs[i] = "my-path"
			case s == "*" && i > 0:
				segs[i] = "my-" + singularKebab(segs[i-1])
			case s == "*":
				segs[i] = "my-" + strings.ReplaceAll(v[1], "_", "-")
			}
		}
		out[v[1]] = strings.Join(segs, "/")
	}
	return out
}

// singularKebab is a collection segment as one item's example name:
// "organizationalUnits" is "organizational-unit".
func singularKebab(collection string) string {
	var b strings.Builder
	for i, r := range strings.TrimSuffix(collection, "s") {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				b.WriteByte('-')
			}
			r += 'a' - 'A'
		}
		b.WriteRune(r)
	}
	return b.String()
}

// examplePattern is an example name for a field referring to a resource:
// its pattern with each variable filled in ("organizationalUnits/{site}" is
// "organizationalUnits/my-site"), or "" when the field refers to none.
func (g *gen) examplePattern(f *protogen.Field) string {
	parent := f.Parent
	if parent == nil {
		return ""
	}
	im := g.api.Message(string(parent.Desc.FullName()))
	if im == nil {
		return ""
	}
	fd := im.Field(string(f.Desc.Name()))
	if fd == nil {
		return ""
	}
	var ref string
	child := false
	switch {
	case fd.Reference != nil && fd.Reference.Type != "":
		ref = fd.Reference.Type
	case fd.Reference != nil:
		ref, child = fd.Reference.ChildType, true
	case fd.Name == "name" && im.Resource != "":
		ref = im.Resource
	default:
		return ""
	}
	r := g.api.Resource(ref)
	if ref == "*" || r == nil || len(r.Patterns) == 0 {
		return ""
	}
	p := r.Patterns[0]
	if child { // a parent: the child's pattern without its last segment pair
		if segs := strings.Split(p, "/"); len(segs) > 2 {
			p = strings.Join(segs[:len(segs)-2], "/")
		}
	}
	segs := strings.Split(p, "/")
	for i, s := range segs {
		if strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}") {
			segs[i] = "my-" + strings.ReplaceAll(strings.Trim(s, "{}"), "_", "-")
		}
	}
	return strings.Join(segs, "/")
}

// fieldGoType is a field's Go type as the root package spells it.
func (g *gen) fieldGoType(f *protogen.Field) string {
	elem := func(fd protoreflect.FieldDescriptor, msg *protogen.Message, enum *protogen.Enum) string {
		switch fd.Kind() {
		case protoreflect.MessageKind, protoreflect.GroupKind:
			return "*" + g.qualified(msg.GoIdent)
		case protoreflect.EnumKind:
			return g.qualified(enum.GoIdent)
		}
		return scalarGo(fd.Kind().String())
	}
	switch {
	case f.Desc.IsMap():
		k, v := f.Message.Fields[0], f.Message.Fields[1]
		return "map[" + elem(k.Desc, k.Message, k.Enum) + "]" + elem(v.Desc, v.Message, v.Enum)
	case f.Desc.IsList():
		return "[]" + elem(f.Desc, f.Message, f.Enum)
	}
	return elem(f.Desc, f.Message, f.Enum)
}

// qualified spells an identifier from the root package: bare for the root
// package's own, pkg.Name otherwise.
func (g *gen) qualified(id protogen.GoIdent) string {
	if string(id.GoImportPath) == g.module {
		return id.GoName
	}
	return declaredName(string(id.GoImportPath), g.types.pkgName) + "." + id.GoName
}

func (g *gen) exampleViews(v *sdkView) []exampleView {
	var out []exampleView
	for _, s := range v.Visible {
		ex := exampleView{Dir: strings.ReplaceAll(s.Key, "_", "-"), Svc: s.Type, Field: s.Field, Access: s.Access(), Kind: "none"}
		pick := func(kind ir.Kind) *methodView {
			for _, m := range s.Methods {
				if m.M.Kind != kind {
					continue
				}
				ok := true
				for _, r := range m.Required {
					f := fieldByName(g.message(m.Params), r.Proto)
					if f == nil || f.Desc.Kind() != protoreflect.StringKind || f.Desc.IsList() {
						ok = false
					}
				}
				if ok {
					return m
				}
			}
			return nil
		}
		m := pick(ir.KindList)
		if m != nil && m.Paged {
			ex.Kind = "list"
		} else if m = pick(ir.KindGet); m != nil {
			ex.Kind = "get"
		}
		if m != nil {
			ex.Method = m.Name
			ex.Params = m.Params
			in := g.message(m.Params)
			for _, r := range m.Required {
				f := fieldByName(in, r.Proto)
				ex.Flags = append(ex.Flags, exampleFlag{Name: strings.ReplaceAll(r.Proto, "_", "-"), GoName: f.GoName, Help: g.examplePattern(f)})
			}
			if ex.Kind == "list" && m.Item != "" {
				if it := g.message(m.Item); it != nil && fieldByName(it, "name") != nil {
					ex.ItemHasName = true
				}
			}
			if ex.Kind == "get" {
				if res := g.message(m.Result); res != nil && fieldByName(res, "name") != nil {
					ex.ItemHasName = true
				}
			}
		}
		out = append(out, ex)
	}
	return out
}

// treeFile is a file read from a directory tree.
type treeFile struct {
	src     string // relative to the config directory
	rel     string // relative to the tree's root
	content []byte
}

// readTree reads every file under dir/sub.
func readTree(dir, sub string) ([]treeFile, error) {
	root := filepath.Join(dir, sub)
	var out []treeFile
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() == ".DS_Store" {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		src, _ := filepath.Rel(dir, p)
		out = append(out, treeFile{src: filepath.ToSlash(src), rel: filepath.ToSlash(rel), content: b})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("sdk: custom files: %w", err)
	}
	return out, nil
}

// libView is what the types and grpc outputs' files see.
type libView struct {
	Module, Title, Description, Version, GoVersion, Output, SPDX, Copyright string
	Deps                                                                    [][2]string
	Packages                                                                []libPackage
	// Stub is a stub constructor for the README: "shoppb.NewShelfServiceClient".
	Stub string
}

type libPackage struct{ Dir, Proto string }

// baseFiles are the repository files of the types and grpc outputs: go.mod,
// LICENSE and a README listing the packages.
func (g *gen) baseFiles() ([]genFile, error) {
	v := &libView{
		Module: g.module, Title: g.cfg.Title, Description: g.cfg.Description, Version: g.in.Version,
		GoVersion: g.goCfg.GoVersion, Output: g.goCfg.Output, SPDX: g.cfg.License.SPDX, Copyright: g.cfg.License.Copyright,
	}
	deps := map[string]string{
		"google.golang.org/protobuf": defaultDeps["google.golang.org/protobuf"],
		resourceNamesModule:          defaultDeps[resourceNamesModule],
	}
	if g.goCfg.Output != "types" {
		deps["google.golang.org/grpc"] = defaultDeps["google.golang.org/grpc"]
	}
	for k, val := range g.goCfg.Dependencies {
		deps[k] = val
	}
	for k, val := range deps {
		v.Deps = append(v.Deps, [2]string{k, val})
	}
	sort.Slice(v.Deps, func(i, j int) bool { return v.Deps[i][0] < v.Deps[j][0] })
	seen := map[string]bool{}
	for _, f := range g.api.Files {
		if !seen[f.Package] {
			seen[f.Package] = true
			v.Packages = append(v.Packages, libPackage{Dir: "pb/" + g.types.pbPkg[f.Package] + "pb", Proto: f.Package})
		}
	}
	sort.Slice(v.Packages, func(i, j int) bool { return v.Packages[i].Dir < v.Packages[j].Dir })
	if len(g.api.Services) > 0 {
		s := g.api.Services[0]
		v.Stub = g.types.pbPkg[s.Package] + "pb.New" + s.ProtoName + "Client"
	}
	var out []genFile
	for _, t := range []struct{ tmpl, path string }{{"repo/go.mod.tmpl", "go.mod"}, {"repo/README.lib.md.tmpl", "README.md"}} {
		b, err := g.renderText(t.tmpl, v)
		if err != nil {
			return nil, err
		}
		out = append(out, genFile{path: t.path, content: b})
	}
	lic, err := g.licenseText()
	if err != nil {
		return nil, err
	}
	return append(out, genFile{path: "LICENSE", content: lic}), nil
}
