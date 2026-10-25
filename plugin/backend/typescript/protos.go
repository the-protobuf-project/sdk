// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

// protos.go writes what GAPIC's clients load at run time instead of the
// output of GAPIC's compileProtos build step (pbjs over the .proto sources,
// which protoc-gen-sdk does not have):
//
//   - src/internal/gapic/protos.json: the protobuf.js JSON descriptors of the
//     selected services and every type they reach, with the
//     google.api.http bindings the fallback (REST) transport sends along,
//     as `pbjs -t json` writes them (options and parsedOptions);
//   - src/internal/gapic/protos.ts: the protos.<package>.I<Message>
//     interfaces GAPIC's clients name in their signatures, as open records:
//     the SDK's own types (src/types.ts) are what callers see, and the
//     facade casts at the boundary.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// jsonObj is a JSON object whose keys keep their insertion order: protobuf.js
// declares fields in the order the descriptors list them.
type jsonObj struct {
	keys []string
	vals map[string]any
}

func newObj() *jsonObj { return &jsonObj{vals: map[string]any{}} }

func (o *jsonObj) set(k string, v any) *jsonObj {
	if _, ok := o.vals[k]; !ok {
		o.keys = append(o.keys, k)
	}
	o.vals[k] = v
	return o
}

func (o *jsonObj) get(k string) any { return o.vals[k] }

func (o *jsonObj) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, k := range o.keys {
		if i > 0 {
			b.WriteByte(',')
		}
		kb, _ := json.Marshal(k)
		b.Write(kb)
		b.WriteByte(':')
		vb, err := json.Marshal(o.vals[k])
		if err != nil {
			return nil, err
		}
		b.Write(vb)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// protosFiles renders protos.json and protos.ts.
func (g *gen) protosFiles() ([]genFile, error) {
	reg := g.types.reg
	root := newObj()
	done := map[string]bool{}
	var msgs []protoreflect.MessageDescriptor
	var addType func(d protoreflect.Descriptor) error
	// nest is the object of the namespace or message d is declared in,
	// created on the way.
	nest := func(d protoreflect.Descriptor) *jsonObj {
		var chain []protoreflect.Descriptor
		for p := d.Parent(); p != nil; p = p.Parent() {
			if _, ok := p.(protoreflect.FileDescriptor); ok {
				break
			}
			chain = append([]protoreflect.Descriptor{p}, chain...)
		}
		cur := root
		names := []string{}
		if pkg := string(d.ParentFile().Package()); pkg != "" {
			names = strings.Split(pkg, ".")
		}
		for _, p := range chain {
			names = append(names, string(p.Name()))
		}
		for _, n := range names {
			nested, _ := cur.get("nested").(*jsonObj)
			if nested == nil {
				nested = newObj()
				cur.set("nested", nested)
			}
			next, _ := nested.get(n).(*jsonObj)
			if next == nil {
				next = newObj()
				nested.set(n, next)
			}
			cur = next
		}
		nested, _ := cur.get("nested").(*jsonObj)
		if nested == nil {
			nested = newObj()
			cur.set("nested", nested)
		}
		return nested
	}
	addType = func(d protoreflect.Descriptor) error {
		full := string(d.FullName())
		if done[full] {
			return nil
		}
		done[full] = true
		if d.ParentFile().Syntax() == protoreflect.Editions {
			return fmt.Errorf("sdk: typescript: %s is declared in %s, an editions file; the TypeScript backend supports proto2 and proto3 files only", full, d.ParentFile().Path())
		}
		// A nested type needs its parent message declared first.
		if pm, ok := d.Parent().(protoreflect.MessageDescriptor); ok {
			if err := addType(pm); err != nil {
				return err
			}
		}
		switch t := d.(type) {
		case protoreflect.EnumDescriptor:
			vals := newObj()
			for i := 0; i < t.Values().Len(); i++ {
				v := t.Values().Get(i)
				vals.set(string(v.Name()), int(v.Number()))
			}
			e := newObj().set("values", vals)
			if t.Options().(*descriptorpb.EnumOptions).GetAllowAlias() {
				e.set("options", newObj().set("allow_alias", true))
			}
			nest(t).set(string(t.Name()), e)
		case protoreflect.MessageDescriptor:
			if t.IsMapEntry() {
				return nil
			}
			msgs = append(msgs, t)
			m := newObj()
			nest(t).set(string(t.Name()), m)
			var oneofs *jsonObj
			for i := 0; i < t.Oneofs().Len(); i++ {
				o := t.Oneofs().Get(i)
				var members []string
				for j := 0; j < o.Fields().Len(); j++ {
					members = append(members, jsName(string(o.Fields().Get(j).Name())))
				}
				if oneofs == nil {
					oneofs = newObj()
				}
				oneofs.set(jsName(string(o.Name())), newObj().set("oneof", members))
			}
			if oneofs != nil {
				m.set("oneofs", oneofs)
			}
			fields := newObj()
			var deps []protoreflect.Descriptor
			for i := 0; i < t.Fields().Len(); i++ {
				fd := t.Fields().Get(i)
				f := newObj()
				val := fd
				if fd.IsMap() {
					f.set("keyType", fd.MapKey().Kind().String())
					val = fd.MapValue()
				} else if fd.IsList() {
					f.set("rule", "repeated")
				}
				switch {
				case val.Message() != nil:
					f.set("type", string(val.Message().FullName()))
					deps = append(deps, val.Message())
				case val.Enum() != nil:
					f.set("type", string(val.Enum().FullName()))
					deps = append(deps, val.Enum())
				default:
					f.set("type", val.Kind().String())
				}
				f.set("id", int(fd.Number()))
				opts := newObj()
				if fd.HasOptionalKeyword() && fd.ParentFile().Syntax() == protoreflect.Proto3 {
					opts.set("proto3_optional", true)
				}
				if fd.IsList() && !fd.IsMap() && fd.ParentFile().Syntax() == protoreflect.Proto2 && isPackable(fd) && !fd.IsPacked() {
					opts.set("packed", false)
				}
				if len(opts.keys) > 0 {
					f.set("options", opts)
				}
				fields.set(jsName(string(fd.Name())), f)
			}
			m.set("fields", fields)
			for _, dep := range deps {
				if err := addType(dep); err != nil {
					return err
				}
			}
		}
		return nil
	}
	// Every selected service, whole: GAPIC's stubs resolve every method of a
	// service, excluded ones too.
	var svcs []protoreflect.ServiceDescriptor
	seenSvc := map[string]bool{}
	for _, s := range g.api.Services {
		if seenSvc[s.Proto] {
			continue
		}
		seenSvc[s.Proto] = true
		d, err := reg.FindDescriptorByName(protoreflect.FullName(s.Proto))
		if err != nil {
			return nil, fmt.Errorf("sdk: typescript: service %s is not in the descriptors", s.Proto)
		}
		svcs = append(svcs, d.(protoreflect.ServiceDescriptor))
	}
	for _, sd := range svcs {
		svc := newObj()
		if host := defaultHost(sd); host != "" {
			svc.set("options", newObj().set("(google.api.default_host)", host))
		}
		methods := newObj()
		for i := 0; i < sd.Methods().Len(); i++ {
			md := sd.Methods().Get(i)
			m := newObj()
			m.set("requestType", string(md.Input().FullName()))
			if md.IsStreamingClient() {
				m.set("requestStream", true)
			}
			m.set("responseType", string(md.Output().FullName()))
			if md.IsStreamingServer() {
				m.set("responseStream", true)
			}
			if rule := httpRule(md); rule != nil {
				opts := newObj()
				parsed := httpRuleObj(rule)
				for _, k := range parsed.keys {
					if k == "additional_bindings" {
						continue
					}
					opts.set("(google.api.http)."+k, parsed.vals[k])
				}
				m.set("options", opts)
				m.set("parsedOptions", []any{newObj().set("(google.api.http)", parsed)})
			}
			methods.set(string(md.Name()), m)
			for _, d := range []protoreflect.Descriptor{md.Input(), md.Output()} {
				if err := addType(d); err != nil {
					return nil, err
				}
			}
		}
		svc.set("methods", methods)
		nest(sd).set(string(sd.Name()), svc)
	}
	sortNested(root)
	js, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return nil, err
	}
	return []genFile{
		{path: "src/internal/gapic/protos.json", content: append(js, '\n')},
		{path: "src/internal/gapic/protos.ts", content: g.protosTS(msgs)},
	}, nil
}

// sortNested sorts every namespace's members by name (types are declared in
// whatever order the services reached them otherwise), recursively; a
// message's fields keep their order.
func sortNested(o *jsonObj) {
	if n, ok := o.get("nested").(*jsonObj); ok {
		sort.Strings(n.keys)
		for _, k := range n.keys {
			if c, ok := n.vals[k].(*jsonObj); ok {
				sortNested(c)
			}
		}
	}
}

func isPackable(fd protoreflect.FieldDescriptor) bool {
	switch fd.Kind() {
	case protoreflect.StringKind, protoreflect.BytesKind, protoreflect.MessageKind, protoreflect.GroupKind:
		return false
	}
	return true
}

func defaultHost(sd protoreflect.ServiceDescriptor) string {
	opts, ok := sd.Options().(*descriptorpb.ServiceOptions)
	if !ok || opts == nil {
		return ""
	}
	h, _ := proto.GetExtension(opts, annotations.E_DefaultHost).(string)
	return h
}

func httpRule(md protoreflect.MethodDescriptor) *annotations.HttpRule {
	opts, ok := md.Options().(*descriptorpb.MethodOptions)
	if !ok || opts == nil {
		return nil
	}
	r, _ := proto.GetExtension(opts, annotations.E_Http).(*annotations.HttpRule)
	if r == nil || r.GetPattern() == nil {
		return nil
	}
	return r
}

// httpRuleObj is an HttpRule as protobuf.js parses the option.
func httpRuleObj(r *annotations.HttpRule) *jsonObj {
	o := newObj()
	switch p := r.GetPattern().(type) {
	case *annotations.HttpRule_Get:
		o.set("get", p.Get)
	case *annotations.HttpRule_Put:
		o.set("put", p.Put)
	case *annotations.HttpRule_Post:
		o.set("post", p.Post)
	case *annotations.HttpRule_Delete:
		o.set("delete", p.Delete)
	case *annotations.HttpRule_Patch:
		o.set("patch", p.Patch)
	case *annotations.HttpRule_Custom:
		o.set("custom", newObj().set("kind", p.Custom.GetKind()).set("path", p.Custom.GetPath()))
	}
	if r.GetBody() != "" {
		o.set("body", r.GetBody())
	}
	if r.GetResponseBody() != "" {
		o.set("response_body", r.GetResponseBody())
	}
	if len(r.GetAdditionalBindings()) > 0 {
		var ab []any
		for _, b := range r.GetAdditionalBindings() {
			ab = append(ab, httpRuleObj(b))
		}
		o.set("additional_bindings", ab)
	}
	return o
}

// protosTS declares the interfaces GAPIC's clients name: I<Message> for
// every message protos.json declares, nested ones in a namespace of their
// parent's name, as protobuf.js's pbts writes them.
func (g *gen) protosTS(msgs []protoreflect.MessageDescriptor) []byte {
	type node struct {
		ifaces []string
		kids   map[string]*node
	}
	root := &node{kids: map[string]*node{}}
	for _, md := range msgs {
		var path []string
		if pkg := string(md.ParentFile().Package()); pkg != "" {
			path = strings.Split(pkg, ".")
		}
		if pm, ok := md.Parent().(protoreflect.MessageDescriptor); ok {
			path = append(path, nestedPath(pm)...)
		}
		n := root
		for _, seg := range path {
			if n.kids[seg] == nil {
				n.kids[seg] = &node{kids: map[string]*node{}}
			}
			n = n.kids[seg]
		}
		n.ifaces = append(n.ifaces, "I"+string(md.Name()))
	}
	var b strings.Builder
	b.WriteString(g.licenseHeader("//"))
	b.WriteString("// Code generated by protoc-gen-sdk " + g.in.Version + ". DO NOT EDIT.\n\n")
	b.WriteString("// The protobuf.js interfaces GAPIC's clients name in their signatures\n")
	b.WriteString("// (protos.<package>.I<Message>). The SDK's own types, in src/types.ts, are\n")
	b.WriteString("// what callers see; these are open records the facade casts to and from.\n\n")
	b.WriteString("/* eslint-disable @typescript-eslint/no-namespace, @typescript-eslint/no-explicit-any */\n")
	var write func(n *node, indent string)
	write = func(n *node, indent string) {
		sort.Strings(n.ifaces)
		for _, i := range n.ifaces {
			b.WriteString(indent + "export interface " + i + " {\n" + indent + "  [field: string]: any;\n" + indent + "}\n")
		}
		for _, k := range sortedKeys(n.kids) {
			b.WriteString(indent + "export namespace " + k + " {\n")
			write(n.kids[k], indent+"  ")
			b.WriteString(indent + "}\n")
		}
	}
	b.WriteString("\n")
	write(root, "")
	return []byte(b.String())
}

// nestedPath is a message's names from its top-level message down.
func nestedPath(md protoreflect.MessageDescriptor) []string {
	var names []string
	for p := protoreflect.Descriptor(md); p != nil; p = p.Parent() {
		if _, ok := p.(protoreflect.FileDescriptor); ok {
			break
		}
		names = append([]string{string(p.Name())}, names...)
	}
	return names
}
