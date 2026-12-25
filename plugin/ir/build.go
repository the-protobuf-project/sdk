// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package ir

// build.go turns descriptors and sdk.yaml into an API. Everything that can
// be wrong with the inputs fails here, with a message that names the proto
// element and the sdk.yaml key that fixes it, so backends only render.

import (
	"errors"
	"fmt"
	"net"
	"path"
	"sort"
	"strconv"
	"strings"

	"github.com/the-protobuf-project/protokit/service"
	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/sdk/plugin/config"
)

// Options are what a backend adds to Build.
type Options struct {
	// Reserved are names the backend's root namespace already uses (Client,
	// Error …); a type or service that would take one fails generation.
	Reserved []string
	// Flatten says the backend puts every proto package's types in one
	// namespace (a TypeScript types barrel): type name collisions left after
	// sdk.yaml's naming rules then fail generation, and types must not take
	// a reserved name. A backend that keeps one namespace per proto package
	// (Go: one package each) leaves it false; the IR still carries the
	// resolved names.
	Flatten bool
}

// Graph returns the Gen of the request being built: kiln's graph and facts for
// all its files. It is a function so a Gen that has to be made (a request
// with a reference image's files added) is made only when something reads it.
type Graph func() (*plugin.Gen, error)

// Build builds the API from the files of a CodeGeneratorRequest (in
// dependency order, as protoc sends them), the files to generate, and the
// config. graph gives the Gen of that request: kiln's graph and facts, which the
// build reads instead of the descriptors, step by step.
func Build(graph Graph, files []*descriptorpb.FileDescriptorProto, toGenerate []string, cfg *config.SDK, opts Options) (*API, error) {
	reg, err := protodesc.NewFiles(&descriptorpb.FileDescriptorSet{File: files})
	if err != nil {
		return nil, fmt.Errorf("sdk: descriptors: %w", err)
	}
	b := &builder{
		graph: graph,
		cfg:   cfg, reg: reg, opts: opts,
		api: &API{
			Name: cfg.Name, Title: cfg.Title, Description: cfg.Description,
		},
		resources:     map[string]*Resource{},
		resourceByMsg: map[string]string{},
		protoNames:    map[string][2]string{},
	}
	for _, f := range files {
		b.order = append(b.order, f.GetName())
	}
	steps := []func() error{
		func() error { return b.selectServices(toGenerate) },
		func() error { return b.protokit(files) },
		b.collectResources,
		b.collectTypes,
		b.nameTypes,
		b.buildServices,
		b.collectErrors,
		b.buildClient,
		b.checkNames,
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return nil, err
		}
	}
	b.api.Index()
	return b.api, nil
}

type builder struct {
	graph Graph // kiln's graph and facts for the request
	cfg   *config.SDK
	reg   *protoregistry.Files
	opts  Options
	api   *API

	order    []string // file paths in dependency order
	services []protoreflect.ServiceDescriptor
	// typeFiles are the files whose types are part of the API.
	typeFiles map[string]bool

	resources     map[string]*Resource
	resourceByMsg map[string]string // message full name -> resource type
	// protoNames are each resource's singular and plural as the API states
	// or implies them, before sdk.yaml's overrides: methods are named after
	// these (CreateOrganizationalUnit), whatever the SDK calls the resource.
	protoNames map[string][2]string
	// pk is protokit's service IR of the selected services' methods, by
	// full method name: AIP classification, HTTP bindings, signatures.
	pk map[string]*service.Method
}

func (b *builder) file(path string) protoreflect.FileDescriptor {
	fd, err := b.reg.FindFileByPath(path)
	if err != nil {
		return nil
	}
	return fd
}

// selectServices resolves sdk.yaml's services (from any file of the input,
// reference images included), or, without any, every service of the files
// to generate.
func (b *builder) selectServices(toGenerate []string) error {
	if len(b.cfg.Services) == 0 {
		for _, p := range toGenerate {
			fd := b.file(p)
			if fd == nil {
				continue
			}
			for i := 0; i < fd.Services().Len(); i++ {
				b.services = append(b.services, fd.Services().Get(i))
			}
		}
		if len(b.services) == 0 {
			return errors.New("sdk: no services: the files generated declare none; list them under services: in sdk.yaml (services of reference images too)")
		}
		for _, sd := range b.services {
			b.cfg.Services = append(b.cfg.Services, config.Service{Proto: string(sd.FullName())})
		}
		return nil
	}
	for _, s := range b.cfg.Services {
		d, err := b.reg.FindDescriptorByName(protoreflect.FullName(s.Proto))
		if err != nil {
			return fmt.Errorf("sdk: services: %s is not in the input; generate its module, or add the module's image under source.references", s.Proto)
		}
		sd, ok := d.(protoreflect.ServiceDescriptor)
		if !ok {
			return fmt.Errorf("sdk: services: %s is not a service", s.Proto)
		}
		b.services = append(b.services, sd)
	}
	return nil
}

// collectResources reads every resource descriptor in the input, applying
// sdk.yaml's naming overrides.
func (b *builder) collectResources() error {
	add := func(rd interface {
		GetType() string
		GetPattern() []string
		GetSingular() string
		GetPlural() string
	}, msg string) {
		r := b.resources[rd.GetType()]
		if r == nil {
			r = &Resource{Type: rd.GetType()}
			b.resources[rd.GetType()] = r
		}
		if len(r.Patterns) == 0 {
			r.Patterns = append([]string(nil), rd.GetPattern()...)
		}
		if r.Singular == "" {
			r.Singular = rd.GetSingular()
		}
		if r.Plural == "" {
			r.Plural = rd.GetPlural()
		}
		if msg != "" {
			r.Message = msg
			b.resourceByMsg[msg] = r.Type
		}
	}
	for _, p := range b.order {
		fd := b.file(p)
		if fd == nil {
			continue
		}
		for _, rd := range fileResources(fd) {
			add(rd, "")
		}
		walkMessages(fd.Messages(), func(md protoreflect.MessageDescriptor) {
			if rd := messageResource(md); rd != nil {
				add(rd, string(md.FullName()))
				r := b.resources[rd.GetType()]
				if nf := rd.GetNameField(); nf != "" {
					r.NameField = nf
				}
				if f := md.Fields().ByName("etag"); f != nil && f.Kind() == protoreflect.StringKind {
					r.EtagField = "etag"
				}
			}
		})
	}
	for _, r := range b.resources {
		sing, plur := r.Singular, r.Plural
		if sing == "" {
			_, kind, _ := strings.Cut(r.Type, "/")
			sing = Camel(kind)
		}
		if plur == "" {
			plur = Plural(sing)
		}
		b.protoNames[r.Type] = [2]string{sing, plur}
		if o, ok := b.cfg.Resources[r.Type]; ok {
			if o.Singular != "" {
				r.Singular = o.Singular
			}
			if o.Plural != "" {
				r.Plural = o.Plural
			}
		}
		if r.Singular == "" {
			_, kind, _ := strings.Cut(r.Type, "/")
			r.Singular = Camel(kind)
		}
		if r.Plural == "" {
			r.Plural = Plural(r.Singular)
		}
		if r.NameField == "" {
			r.NameField = "name"
		}
	}
	// Parents, from the patterns.
	byPattern := map[string]string{}
	for _, r := range b.resources {
		for _, p := range r.Patterns {
			byPattern[patternShape(p)] = r.Type
		}
	}
	for _, r := range b.resources {
		seen := map[string]bool{}
		for _, p := range r.Patterns {
			segs := strings.Split(p, "/")
			if len(segs) < 4 {
				continue
			}
			parent := strings.Join(segs[:len(segs)-2], "/")
			if t, ok := byPattern[patternShape(parent)]; ok && t != r.Type && !seen[t] {
				seen[t] = true
				r.Parents = append(r.Parents, t)
			}
		}
		sort.Strings(r.Parents)
	}
	return nil
}

// patternShape replaces a pattern's variables by "*", so patterns compare by
// shape: "webhooks/{webhook}" and "webhooks/{wh}" are one shape.
func patternShape(p string) string {
	segs := strings.Split(p, "/")
	for i, s := range segs {
		if strings.HasPrefix(s, "{") {
			segs[i] = "*"
		}
	}
	return strings.Join(segs, "/")
}

func walkMessages(ms protoreflect.MessageDescriptors, fn func(protoreflect.MessageDescriptor)) {
	for i := 0; i < ms.Len(); i++ {
		m := ms.Get(i)
		fn(m)
		walkMessages(m.Messages(), fn)
	}
}

func walkEnums(fd protoreflect.FileDescriptor, fn func(protoreflect.EnumDescriptor)) {
	for i := 0; i < fd.Enums().Len(); i++ {
		fn(fd.Enums().Get(i))
	}
	walkMessages(fd.Messages(), func(m protoreflect.MessageDescriptor) {
		for i := 0; i < m.Enums().Len(); i++ {
			fn(m.Enums().Get(i))
		}
	})
}

// isGoogle reports whether a file belongs to a google.* package, whose types
// languages take from their own libraries.
func isGoogle(fd protoreflect.FileDescriptor) bool {
	return strings.HasPrefix(string(fd.Package()), "google.") || string(fd.Package()) == "google"
}

// collectTypes finds the files whose types are part of the API: those
// declaring the selected services' request and response messages, and every
// file a type in one of them references, transitively. A file is taken
// whole, as protoc-gen-go and its peers generate whole files.
func (b *builder) collectTypes() error {
	b.typeFiles = map[string]bool{}
	var queue []protoreflect.FileDescriptor
	enqueue := func(fd protoreflect.FileDescriptor) {
		if fd == nil || isGoogle(fd) || b.typeFiles[fd.Path()] {
			return
		}
		b.typeFiles[fd.Path()] = true
		queue = append(queue, fd)
	}
	for _, sd := range b.services {
		for i := 0; i < sd.Methods().Len(); i++ {
			m := sd.Methods().Get(i)
			enqueue(m.Input().ParentFile())
			enqueue(m.Output().ParentFile())
		}
	}
	for len(queue) > 0 {
		fd := queue[0]
		queue = queue[1:]
		walkMessages(fd.Messages(), func(md protoreflect.MessageDescriptor) {
			for i := 0; i < md.Fields().Len(); i++ {
				f := md.Fields().Get(i)
				if f.Message() != nil {
					enqueue(f.Message().ParentFile())
				}
				if f.Enum() != nil {
					enqueue(f.Enum().ParentFile())
				}
			}
		})
	}
	for _, p := range b.order {
		if !b.typeFiles[p] {
			continue
		}
		fd := b.file(p)
		f := &File{Path: p, Package: string(fd.Package())}
		for i := 0; i < fd.Imports().Len(); i++ {
			if dep := fd.Imports().Get(i).Path(); b.typeFiles[dep] {
				f.Dependencies = append(f.Dependencies, dep)
			}
		}
		b.api.Files = append(b.api.Files, f)
		walkMessages(fd.Messages(), func(md protoreflect.MessageDescriptor) {
			b.api.Messages = append(b.api.Messages, b.message(md))
		})
		walkEnums(fd, func(ed protoreflect.EnumDescriptor) {
			b.api.Enums = append(b.api.Enums, enum(ed))
		})
	}
	sort.Slice(b.api.Messages, func(i, j int) bool { return b.api.Messages[i].FullName < b.api.Messages[j].FullName })
	sort.Slice(b.api.Enums, func(i, j int) bool { return b.api.Enums[i].FullName < b.api.Enums[j].FullName })
	return nil
}

// nesting is a type's names from its top-level ancestor down: Hold.Window
// gives [Hold Window].
func nesting(d protoreflect.Descriptor) []string {
	var names []string
	for p := d; p != nil; p = p.Parent() {
		if _, ok := p.(protoreflect.FileDescriptor); ok {
			break
		}
		names = append([]string{string(p.Name())}, names...)
	}
	return names
}

func (b *builder) message(md protoreflect.MessageDescriptor) *Message {
	names := nesting(md)
	m := &Message{
		FullName: string(md.FullName()), Package: string(md.ParentFile().Package()), File: md.ParentFile().Path(),
		Name: names[0], Path: names[1:], ProtoName: string(md.Name()),
		Resource: b.resourceByMsg[string(md.FullName())], MapEntry: md.IsMapEntry(),
		Doc: comment(md), Deprecated: deprecated(md),
	}
	if len(m.Path) == 0 {
		m.Path = nil
	}
	for i := 0; i < md.Oneofs().Len(); i++ {
		if o := md.Oneofs().Get(i); !o.IsSynthetic() {
			m.Oneofs = append(m.Oneofs, string(o.Name()))
		}
	}
	for i := 0; i < md.Fields().Len(); i++ {
		m.Fields = append(m.Fields, field(md.Fields().Get(i)))
	}
	return m
}

func field(fd protoreflect.FieldDescriptor) *Field {
	f := &Field{
		Name: string(fd.Name()), JSONName: fd.JSONName(), Number: int(fd.Number()),
		Type: kindName(fd), Repeated: fd.IsList(), Map: fd.IsMap(), Optional: fd.HasOptionalKeyword(),
		Behaviors: fieldBehaviors(fd), Reference: resourceReference(fd),
		Doc: comment(fd), Deprecated: deprecated(fd),
	}
	if o := fd.ContainingOneof(); o != nil && !o.IsSynthetic() {
		f.Oneof = string(o.Name())
	}
	switch {
	case fd.IsMap():
		f.Type, f.MapKey, f.MapValue = "map", kindName(fd.MapKey()), typeRef(fd.MapValue())
	case fd.Message() != nil:
		f.TypeName = string(fd.Message().FullName())
	case fd.Enum() != nil:
		f.TypeName = string(fd.Enum().FullName())
	}
	return f
}

func kindName(fd protoreflect.FieldDescriptor) string {
	switch fd.Kind() {
	case protoreflect.MessageKind, protoreflect.GroupKind:
		return "message"
	case protoreflect.EnumKind:
		return "enum"
	}
	return fd.Kind().String()
}

func typeRef(fd protoreflect.FieldDescriptor) string {
	switch {
	case fd.Message() != nil:
		return string(fd.Message().FullName())
	case fd.Enum() != nil:
		return string(fd.Enum().FullName())
	}
	return fd.Kind().String()
}

func enum(ed protoreflect.EnumDescriptor) *Enum {
	names := nesting(ed)
	e := &Enum{
		FullName: string(ed.FullName()), Package: string(ed.ParentFile().Package()), File: ed.ParentFile().Path(),
		Name: names[0], Path: names[1:], ProtoName: string(ed.Name()),
		Doc: comment(ed), Deprecated: deprecated(ed),
	}
	if len(e.Path) == 0 {
		e.Path = nil
	}
	for i := 0; i < ed.Values().Len(); i++ {
		v := ed.Values().Get(i)
		e.Values = append(e.Values, &EnumValue{Name: string(v.Name()), Number: int(v.Number()), Doc: comment(v)})
	}
	return e
}

// nameTypes gives every top-level type its SDK name: sdk.yaml's rename
// first, then the collision rules, in order, to names two packages declare.
// Nested types follow their top-level ancestor.
func (b *builder) nameTypes() error {
	type decl struct{ full, pkg string }
	var decls []*decl
	topNames := map[string]string{} // top-level full name -> SDK name
	for _, m := range b.api.Messages {
		if len(m.Path) == 0 {
			decls = append(decls, &decl{full: m.FullName, pkg: m.Package})
		}
	}
	for _, e := range b.api.Enums {
		if len(e.Path) == 0 {
			decls = append(decls, &decl{full: e.FullName, pkg: e.Package})
		}
	}
	for _, d := range decls {
		name := d.full[strings.LastIndex(d.full, ".")+1:]
		if n, ok := b.cfg.Naming.Rename[d.full]; ok {
			name = n
		}
		topNames[d.full] = name
	}
	for full := range b.cfg.Naming.Rename {
		if _, ok := topNames[full]; !ok {
			b.api.Warnings = append(b.api.Warnings, fmt.Sprintf("naming.rename: %s is not a top-level type of the API; ignored", full))
		}
	}
	matches := func(rule config.CollisionRule, pkg string) bool {
		if p, ok := strings.CutSuffix(rule.Package, ".*"); ok {
			return pkg == p || strings.HasPrefix(pkg, p+".")
		}
		return pkg == rule.Package
	}
	collisions := func() map[string][]*decl {
		by := map[string][]*decl{}
		for _, d := range decls {
			by[topNames[d.full]] = append(by[topNames[d.full]], d)
		}
		for n, ds := range by {
			if len(ds) < 2 {
				delete(by, n)
			}
		}
		return by
	}
	for _, rule := range b.cfg.Naming.Collisions {
		if rule.All {
			for _, d := range decls {
				if matches(rule, d.pkg) {
					if _, renamed := b.cfg.Naming.Rename[d.full]; !renamed {
						topNames[d.full] = rule.Prefix + topNames[d.full]
					}
				}
			}
			continue
		}
		for _, ds := range collisions() {
			for _, d := range ds {
				if matches(rule, d.pkg) {
					topNames[d.full] = rule.Prefix + topNames[d.full]
				}
			}
		}
	}
	if left := collisions(); len(left) > 0 && b.opts.Flatten {
		var lines []string
		for n, ds := range left {
			var fulls []string
			for _, d := range ds {
				fulls = append(fulls, d.full)
			}
			sort.Strings(fulls)
			lines = append(lines, fmt.Sprintf("%s is declared by %s", n, strings.Join(fulls, ", ")))
		}
		sort.Strings(lines)
		return fmt.Errorf("sdk: type names collide in the SDK's one namespace:\n  %s\n"+
			"resolve each in sdk.yaml, either with a prefix for one package's colliding names:\n"+
			"  naming:\n    collisions:\n      - {package: <proto package>, prefix: <Prefix>}\n"+
			"or by renaming one type:\n  naming:\n    rename:\n      <full name>: <NewName>",
			strings.Join(lines, "\n  "))
	}
	for _, m := range b.api.Messages {
		top := m.FullName
		if len(m.Path) > 0 {
			top = strings.TrimSuffix(m.FullName, "."+strings.Join(m.Path, "."))
		}
		m.Name = topNames[top]
	}
	for _, e := range b.api.Enums {
		top := e.FullName
		if len(e.Path) > 0 {
			top = strings.TrimSuffix(e.FullName, "."+strings.Join(e.Path, "."))
		}
		e.Name = topNames[top]
	}
	return nil
}

// buildServices builds each selected service's tree.
func (b *builder) buildServices() error {
	byName := map[string]*Service{}
	for i, sd := range b.services {
		sc := b.cfg.Services[i]
		svc, err := b.service(sd, sc)
		if err != nil {
			return err
		}
		if other, ok := byName[svc.Name]; ok {
			return fmt.Errorf("sdk: services %s and %s both take the client field %s; set name: on one in sdk.yaml", other.Proto, svc.Proto, svc.Name)
		}
		byName[svc.Name] = svc
		b.api.Services = append(b.api.Services, svc)
	}
	for i, sc := range b.cfg.Services {
		svc := b.api.Services[i]
		for _, n := range sc.Nest {
			if _, ok := byName[n]; !ok {
				return fmt.Errorf("sdk: services[%s].nest: %s is not the name of a selected service", svc.Name, n)
			}
			if n == svc.Name {
				return fmt.Errorf("sdk: services[%s].nest: a service cannot nest itself", svc.Name)
			}
			svc.Nested = append(svc.Nested, n)
		}
	}
	var types []string
	for _, r := range b.resources {
		types = append(types, r.Type)
	}
	sort.Strings(types)
	used := map[string]bool{}
	b.api.Walk(func(s *Service) {
		if s.Resource != "" {
			used[s.Resource] = true
		}
		for _, m := range s.Methods {
			if m.Resource != "" {
				used[m.Resource] = true
			}
		}
	})
	for _, t := range types {
		if used[t] {
			b.api.Resources = append(b.api.Resources, b.resources[t])
		}
	}
	return nil
}

// methodPlan is one method before placement in the tree.
type methodPlan struct {
	md       protoreflect.MethodDescriptor
	method   *Method
	resource string
}

func (b *builder) service(sd protoreflect.ServiceDescriptor, sc config.Service) (*Service, error) {
	var plans []*methodPlan
	for i := 0; i < sd.Methods().Len(); i++ {
		md := sd.Methods().Get(i)
		mc := b.cfg.Methods[string(md.FullName())]
		if mc.Exclude {
			continue
		}
		m, err := b.method(md)
		if err != nil {
			return nil, err
		}
		if mc.Name != "" {
			m.Name = mc.Name
		}
		plans = append(plans, &methodPlan{md: md, method: m, resource: m.Resource})
	}

	// The service's resources and the tree they form.
	inService := map[string]bool{}
	for _, p := range plans {
		if p.resource != "" {
			inService[p.resource] = true
		}
	}
	parentIn := func(t string) string {
		for _, p := range b.resources[t].Parents {
			if inService[p] {
				return p
			}
		}
		return ""
	}
	var tops []string
	for t := range inService {
		if parentIn(t) == "" {
			tops = append(tops, t)
		}
	}
	sort.Strings(tops)
	primary := ""
	switch {
	case len(tops) == 1:
		primary = tops[0]
	case len(tops) > 1:
		// The resource the service is named after.
		stem := strings.TrimSuffix(string(sd.Name()), "Service")
		for _, t := range tops {
			r := b.resources[t]
			if Pascal(r.Singular) == stem || Pascal(r.Plural) == stem {
				primary = t
			}
		}
	}

	root := &Service{
		Proto: string(sd.FullName()), ProtoName: string(sd.Name()), Package: string(sd.ParentFile().Package()),
		File: sd.ParentFile().Path(), DefaultHost: defaultHost(sd), Resource: primary,
		Doc: comment(sd), Deprecated: deprecated(sd), Hidden: sc.Hidden,
	}
	if sc.Doc != "" {
		root.Doc = sc.Doc
	}
	root.Name = sc.Name
	if root.Name == "" {
		if primary != "" {
			root.Name = Pascal(b.resources[primary].Plural)
		} else {
			root.Name = Pascal(strings.TrimSuffix(string(sd.Name()), "Service"))
		}
	}
	root.Key = sc.Key
	if root.Key == "" {
		root.Key = Snake(root.Name)
	}
	root.TypeName = sc.Type
	if root.TypeName == "" {
		root.TypeName = b.singularName(root.Name, primary) + "Service"
	}
	root.Path = []string{root.Name}

	nodes := map[string]*Service{}
	if primary != "" {
		nodes[primary] = root
	}
	var node func(t string) *Service
	node = func(t string) *Service {
		if n, ok := nodes[t]; ok {
			return n
		}
		parent := root
		if p := parentIn(t); p != "" {
			parent = node(p)
		}
		r := b.resources[t]
		n := &Service{
			Name: Pascal(r.Plural), Key: root.Key, Proto: root.Proto, ProtoName: root.ProtoName,
			Package: root.Package, File: root.File, DefaultHost: root.DefaultHost, Resource: t,
		}
		n.TypeName = strings.TrimSuffix(parent.TypeName, "Service") + Pascal(r.Singular) + "Service"
		n.Path = append(append([]string(nil), parent.Path...), n.Name)
		parent.Children = append(parent.Children, n)
		nodes[t] = n
		return n
	}
	for _, p := range plans {
		target := root
		if p.resource != "" {
			target = node(p.resource)
		}
		target.Methods = append(target.Methods, p.method)
	}
	// Two methods of one node must not share a verb.
	var check func(*Service) error
	check = func(s *Service) error {
		seen := map[string]string{}
		for _, m := range s.Methods {
			if other, ok := seen[m.Name]; ok {
				return fmt.Errorf("sdk: %s and %s both become %s.%s; rename one in sdk.yaml:\n  methods:\n    %s: {name: <Verb>}",
					other, m.FullName, strings.Join(s.Path, "."), m.Name, m.FullName)
			}
			seen[m.Name] = m.FullName
			if m.Pagination != nil {
				seen[m.Name+"AutoPaging"] = m.FullName
			}
		}
		for _, c := range s.Children {
			if err := check(c); err != nil {
				return err
			}
		}
		return nil
	}
	return root, check(root)
}

// singularName is a field name's singular: the resource's singular when the
// name is the resource's plural, else Singular.
func (b *builder) singularName(name, resource string) string {
	if resource != "" {
		r := b.resources[resource]
		if Pascal(r.Plural) == name {
			return Pascal(r.Singular)
		}
	}
	return Singular(name)
}

// standard maps protokit's AIP classification to the SDK's kind and verb,
// and whether the method is named after the resource's plural.
var standard = map[service.MethodPattern]struct {
	prefix string
	kind   Kind
	plural bool
	sdk    string
}{
	service.PatternCreate:      {"Create", KindCreate, false, "New"},
	service.PatternGet:         {"Get", KindGet, false, "Get"},
	service.PatternUpdate:      {"Update", KindUpdate, false, "Update"},
	service.PatternDelete:      {"Delete", KindDelete, false, "Delete"},
	service.PatternUndelete:    {"Undelete", KindUndelete, false, "Undelete"},
	service.PatternList:        {"List", KindList, true, "List"},
	service.PatternBatchGet:    {"BatchGet", KindBatchGet, true, "BatchGet"},
	service.PatternBatchCreate: {"BatchCreate", KindBatchCreate, true, "BatchNew"},
	service.PatternBatchUpdate: {"BatchUpdate", KindBatchUpdate, true, "BatchUpdate"},
	service.PatternBatchDelete: {"BatchDelete", KindBatchDelete, true, "BatchDelete"},
}

// method classifies one RPC.
func (b *builder) method(md protoreflect.MethodDescriptor) (*Method, error) {
	m := &Method{
		RPC: string(md.Name()), FullName: string(md.FullName()),
		GRPCPath: fmt.Sprintf("/%s/%s", md.Parent().FullName(), md.Name()),
		Input:    string(md.Input().FullName()), OutputType: string(md.Output().FullName()),
		Doc: comment(md), Deprecated: deprecated(md),
	}
	pm := b.pk[string(md.FullName())]
	if pm != nil {
		for i, bd := range pm.Bindings {
			h := &HTTPRule{Method: bd.HTTPMethod, Path: bd.Template.Raw, Verb: bd.Verb}
			if bd.Body != nil {
				if bd.Body.Wildcard {
					h.Body = "*"
				} else if bd.Body.Field != nil {
					h.Body = strings.Join(bd.Body.Field.Proto, ".")
				}
			}
			for _, pp := range bd.PathParams {
				h.PathParams = append(h.PathParams, strings.Join(pp.Path.Proto, "."))
			}
			if i == 0 {
				m.HTTP = h
			} else {
				m.AdditionalHTTP = append(m.AdditionalHTTP, h)
			}
		}
		m.Signatures = pm.Signatures
	}
	if m.OutputType != "google.protobuf.Empty" {
		m.Output = m.OutputType
	}
	switch {
	case md.IsStreamingClient() && md.IsStreamingServer():
		m.Streaming = BidiStreaming
	case md.IsStreamingClient():
		m.Streaming = ClientStreaming
	case md.IsStreamingServer():
		m.Streaming = ServerStreaming
	}
	m.LRO = m.OutputType == "google.longrunning.Operation"
	in := md.Input()

	for i := 0; i < in.Fields().Len(); i++ {
		f := in.Fields().Get(i)
		for _, bh := range fieldBehaviors(f) {
			if bh == "REQUIRED" {
				m.Required = append(m.Required, string(f.Name()))
			}
		}
	}

	// Standard methods, as protokit classifies them, on the resource their
	// name names.
	name := string(md.Name())
	if pm != nil {
		if v, ok := standard[pm.Pattern]; ok {
			if rest, ok := strings.CutPrefix(name, v.prefix); ok && rest != "" {
				if t := b.resourceNamed(rest, v.plural); t != "" {
					m.Kind, m.Name, m.Resource = v.kind, v.sdk, t
				}
			}
		}
	}
	if m.Kind == "" {
		// Custom methods: on a resource named by `name`, or on a collection
		// named by `parent`.
		if t := b.referenced(in, "name", false); t != "" {
			m.Kind, m.Resource = KindCustom, t
		} else if t := b.referenced(in, "parent", true); t != "" {
			m.Kind, m.Resource = KindCustom, t
		} else {
			m.Kind = KindService
			m.Name = name
		}
		if m.Kind == KindCustom {
			if m.HTTP != nil {
				m.Verb = m.HTTP.Verb
			}
			r := b.resources[m.Resource]
			switch {
			case m.Verb != "":
				m.Name = Pascal(m.Verb)
			default:
				pn := b.protoNames[m.Resource]
				m.Name = stripWord(name, Pascal(r.Singular), Pascal(r.Plural), Pascal(pn[0]), Pascal(pn[1]))
			}
			if m.Name == "" {
				m.Name = name
			}
		}
	}

	// Roles of request fields.
	if f := in.Fields().ByName("name"); f != nil && f.Kind() == protoreflect.StringKind {
		m.NameField = "name"
	}
	if f := in.Fields().ByName("parent"); f != nil && f.Kind() == protoreflect.StringKind {
		m.ParentField = "parent"
	}
	if m.Resource != "" {
		r := b.resources[m.Resource]
		if r.Message != "" {
			for i := 0; i < in.Fields().Len(); i++ {
				f := in.Fields().Get(i)
				if f.Message() != nil && string(f.Message().FullName()) == r.Message && !f.IsList() {
					m.ResourceField = string(f.Name())
					break
				}
			}
		}
		for _, sing := range []string{r.Singular, b.protoNames[m.Resource][0]} {
			if id := in.Fields().ByName(protoreflect.Name(Snake(sing) + "_id")); id != nil && m.Kind == KindCreate {
				m.IDField = string(id.Name())
			}
		}
	}
	if f := in.Fields().ByName("update_mask"); f != nil && f.Message() != nil && f.Message().FullName() == "google.protobuf.FieldMask" {
		m.UpdateMaskField = "update_mask"
	}
	if f := in.Fields().ByName("etag"); f != nil && f.Kind() == protoreflect.StringKind {
		m.EtagField = "etag"
	}
	m.Pagination = pagination(md)
	return m, nil
}

// resourceNamed finds the resource whose singular (or plural) is rest in
// PascalCase.
func (b *builder) resourceNamed(rest string, plural bool) string {
	var found []string
	for t, r := range b.resources {
		names := [][2]string{{r.Singular, r.Plural}, b.protoNames[t]}
		for _, nm := range names {
			n := nm[0]
			if plural {
				n = nm[1]
			}
			if Pascal(n) == rest {
				found = append(found, t)
				break
			}
		}
	}
	if len(found) == 0 {
		return ""
	}
	sort.Strings(found)
	// Prefer a resource backed by a message in the input.
	for _, t := range found {
		if b.resources[t].Message != "" {
			return t
		}
	}
	return found[0]
}

// referenced is the resource type field's resource_reference names (its
// type, or child type for a parent).
func (b *builder) referenced(in protoreflect.MessageDescriptor, field string, child bool) string {
	f := in.Fields().ByName(protoreflect.Name(field))
	if f == nil || f.Kind() != protoreflect.StringKind {
		return ""
	}
	ref := resourceReference(f)
	if ref == nil {
		return ""
	}
	t := ref.Type
	if child {
		t = ref.ChildType
	}
	if _, ok := b.resources[t]; !ok {
		return ""
	}
	return t
}

// stripWord removes the first of words found in name: RotateWebhookSecret
// without Webhook is RotateSecret.
func stripWord(name string, words ...string) string {
	for _, w := range words {
		if w != "" && strings.Contains(name, w) {
			return strings.Replace(name, w, "", 1)
		}
	}
	return name
}

// pagination recognizes AIP-158 paging.
func pagination(md protoreflect.MethodDescriptor) *Pagination {
	in, out := md.Input(), md.Output()
	size := in.Fields().ByName("page_size")
	if size == nil {
		size = in.Fields().ByName("max_results")
	}
	tok, next := in.Fields().ByName("page_token"), out.Fields().ByName("next_page_token")
	if size == nil || tok == nil || next == nil || md.IsStreamingServer() || md.IsStreamingClient() {
		return nil
	}
	if (size.Kind() != protoreflect.Int32Kind && size.Kind() != protoreflect.Uint32Kind) ||
		tok.Kind() != protoreflect.StringKind || next.Kind() != protoreflect.StringKind {
		return nil
	}
	// The items: the repeated field, or with several, the first by number
	// (GAPIC's choice).
	var items protoreflect.FieldDescriptor
	for i := 0; i < out.Fields().Len(); i++ {
		f := out.Fields().Get(i)
		if !f.IsList() && !f.IsMap() {
			continue
		}
		if items == nil || f.Number() < items.Number() {
			items = f
		}
	}
	if items == nil || items.IsMap() {
		return nil
	}
	p := &Pagination{
		PageSizeField: string(size.Name()), PageTokenField: string(tok.Name()),
		NextPageTokenField: string(next.Name()), ItemsField: string(items.Name()),
	}
	if items.Message() != nil {
		p.ItemType, p.ItemIsMessage = string(items.Message().FullName()), true
	} else {
		p.ItemType = kindName(items)
	}
	return p
}

// collectErrors reads the error domains of every package a selected service
// or an API type lives in.
func (b *builder) collectErrors() error {
	pkgs := map[string]bool{}
	for _, sd := range b.services {
		pkgs[string(sd.ParentFile().Package())] = true
	}
	for _, f := range b.api.Files {
		pkgs[f.Package] = true
	}
	allowed := map[string]bool{}
	for _, d := range b.cfg.Errors.Domains {
		allowed[d] = true
	}
	type key struct{ domain, reason string }
	reasons := map[key]*ErrorReason{}
	for _, p := range b.order {
		fd := b.file(p)
		if fd == nil || !pkgs[string(fd.Package())] {
			continue
		}
		var err error
		walkEnums(fd, func(ed protoreflect.EnumDescriptor) {
			if err != nil {
				return
			}
			domain, ok := errorDomain(ed)
			if !ok {
				return
			}
			if domain == "" {
				err = fmt.Errorf("sdk: %s: (service.v1.error_domain) has no domain", ed.FullName())
				return
			}
			if len(allowed) > 0 && !allowed[domain] {
				return
			}
			d := &ErrorDomain{Domain: domain, Enum: string(ed.FullName()), Package: string(fd.Package())}
			prefix := ScreamingSnake(string(ed.Name())) + "_"
			for i := 0; i < ed.Values().Len(); i++ {
				v := ed.Values().Get(i)
				if v.Number() == 0 {
					continue
				}
				ro, ok := errorReason(v)
				if !ok {
					err = fmt.Errorf("sdk: %s: every reason of an error_domain enum needs (service.v1.error_reason) with a code", v.FullName())
					return
				}
				if !rpcCodes[ro.Code] {
					err = fmt.Errorf("sdk: %s: code %q is not a google.rpc.Code name", v.FullName(), ro.Code)
					return
				}
				reason := strings.TrimPrefix(string(v.Name()), prefix)
				k := key{domain, reason}
				if r, ok := reasons[k]; ok {
					if r.Code != ro.Code {
						err = fmt.Errorf("sdk: reason %s of domain %s has code %s in %s and %s in %s", reason, domain, r.Code, r.Packages[0], ro.Code, fd.Package())
						return
					}
					r.Packages = appendUnique(r.Packages, string(fd.Package()))
					d.Reasons = append(d.Reasons, r)
					continue
				}
				name := Pascal(strings.ToLower(reason))
				if n, ok := b.cfg.Errors.Rename[domain+"/"+reason]; ok {
					name = n // this domain's reason only
				} else if n, ok := b.cfg.Errors.Rename[reason]; ok {
					name = n
				}
				r := &ErrorReason{
					Reason: reason, Name: name, Code: ro.Code, Description: ro.Description, Fix: ro.Fix,
					Detail: detailKinds[ro.Detail], Retryable: ro.Retryable, Packages: []string{string(fd.Package())},
				}
				reasons[k] = r
				d.Reasons = append(d.Reasons, r)
			}
			b.api.Errors = append(b.api.Errors, d)
		})
		if err != nil {
			return err
		}
	}
	// One sentinel name per (domain, reason).
	names := map[string]key{}
	var ks []key
	for k := range reasons {
		ks = append(ks, k)
	}
	sort.Slice(ks, func(i, j int) bool {
		if ks[i].domain != ks[j].domain {
			return ks[i].domain < ks[j].domain
		}
		return ks[i].reason < ks[j].reason
	})
	for _, k := range ks {
		r := reasons[k]
		if other, ok := names[r.Name]; ok {
			return fmt.Errorf("sdk: error reasons %s (%s) and %s (%s) both become sentinel %s; rename one, by domain/reason:\n  errors:\n    rename:\n      %s/%s: <Name>",
				other.reason, other.domain, k.reason, k.domain, r.Name, k.domain, k.reason)
		}
		names[r.Name] = k
	}
	return nil
}

func appendUnique(xs []string, x string) []string {
	for _, y := range xs {
		if y == x {
			return xs
		}
	}
	return append(xs, x)
}

func (b *builder) buildClient() error {
	c := b.cfg.Client
	endpoint := c.Endpoint
	if endpoint == "" {
		for _, s := range b.api.Services {
			if s.DefaultHost != "" {
				endpoint = s.DefaultHost
				break
			}
		}
	}
	if endpoint == "" {
		return errors.New("sdk: no endpoint: set client.endpoint in sdk.yaml (no selected service has google.api.default_host)")
	}
	host, port, target := endpoint, 443, ""
	if strings.HasPrefix(endpoint, "unix:") {
		// A Unix socket, as gRPC names it: unix:path or unix:///abs/path.
		if strings.TrimPrefix(strings.TrimPrefix(endpoint, "unix:"), "//") == "" {
			return fmt.Errorf("sdk: client.endpoint: no socket path in %q (unix:///abs/path.sock or unix:rel/path.sock)", endpoint)
		}
		host, port, target = "localhost", 0, endpoint
	} else if h, p, err := net.SplitHostPort(endpoint); err == nil {
		n, err := strconv.Atoi(p)
		if err != nil {
			return fmt.Errorf("sdk: client.endpoint: bad port in %q", endpoint)
		}
		host, port = h, n
	}
	b.api.Client = Client{
		Host: host, Port: port, Target: target, TLS: c.TLSEnabled(), EnvPrefix: c.EnvPrefix,
		Auth: c.Auth.Type, Metadata: c.Metadata, TimeoutSeconds: c.TimeoutDuration().Seconds(),
		MaxRetries: c.Retries(),
	}
	if c.Auth.Type != config.AuthNone {
		b.api.Client.AuthHeader, b.api.Client.AuthEnv = c.Auth.Header, c.Auth.Env
	}
	return nil
}

// checkNames refuses an SDK whose service type names collide with each
// other, with an API type, or with a name the backend reserves.
func (b *builder) checkNames() error {
	taken := map[string]string{}
	for _, r := range b.opts.Reserved {
		taken[r] = "a name the SDK itself declares"
	}
	for _, m := range b.api.Messages {
		if len(m.Path) == 0 && b.opts.Flatten {
			if what, ok := taken[m.Name]; ok {
				return fmt.Errorf("sdk: message %s takes the name %s, already %s; rename it in sdk.yaml:\n  naming:\n    rename:\n      %s: <NewName>", m.FullName, m.Name, what, m.FullName)
			}
			taken[m.Name] = "message " + m.FullName
		}
	}
	for _, e := range b.api.Enums {
		if len(e.Path) == 0 && b.opts.Flatten {
			if what, ok := taken[e.Name]; ok {
				return fmt.Errorf("sdk: enum %s takes the name %s, already %s; rename it in sdk.yaml:\n  naming:\n    rename:\n      %s: <NewName>", e.FullName, e.Name, what, e.FullName)
			}
			taken[e.Name] = "enum " + e.FullName
		}
	}
	var err error
	b.api.Walk(func(s *Service) {
		if err != nil {
			return
		}
		if what, ok := taken[s.TypeName]; ok {
			err = fmt.Errorf("sdk: service %s (%s) takes the type name %s, already %s; set type: for it in sdk.yaml", strings.Join(s.Path, "."), s.Proto, s.TypeName, what)
			return
		}
		taken[s.TypeName] = "service " + strings.Join(s.Path, ".")
	})
	return err
}

// protokit builds protokit's service IR over the selected services' files:
// the AIP classification, HTTP bindings and method signatures of every
// method, read the way the rest of the-protobuf-project's generators read
// them.
func (b *builder) protokit(files []*descriptorpb.FileDescriptorProto) error {
	gen := map[string]bool{}
	for _, sd := range b.services {
		gen[sd.ParentFile().Path()] = true
	}
	req := &pluginpb.CodeGeneratorRequest{}
	for _, f := range files {
		f = proto.Clone(f).(*descriptorpb.FileDescriptorProto)
		if f.GetOptions().GetGoPackage() == "" {
			// protogen insists on a Go package; this one is never emitted.
			if f.Options == nil {
				f.Options = &descriptorpb.FileOptions{}
			}
			f.Options.GoPackage = proto.String("sdk.invalid/" + path.Dir(f.GetName()) + ";p")
		}
		req.ProtoFile = append(req.ProtoFile, f)
		if gen[f.GetName()] {
			req.FileToGenerate = append(req.FileToGenerate, f.GetName())
		}
	}
	plugin, err := protogen.Options{}.New(req)
	if err != nil {
		return fmt.Errorf("sdk: descriptors: %w", err)
	}
	ir, err := service.Build(plugin, service.Options{})
	if err != nil {
		return fmt.Errorf("sdk: %w", err)
	}
	b.pk = map[string]*service.Method{}
	for _, s := range ir.Services {
		for _, m := range s.Methods {
			b.pk[m.FullName] = m
		}
	}
	return nil
}
