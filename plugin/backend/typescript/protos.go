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
	"encoding/json"
	"fmt"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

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
