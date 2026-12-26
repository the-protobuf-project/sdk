// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

import (
	"fmt"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// protosNester returns the function that finds, creating it on the way, the
// "nested" object of the namespace or message a descriptor is declared in,
// under root.
func protosNester(root *jsonObj) func(d protoreflect.Descriptor) *jsonObj {
	// nest is the object of the namespace or message d is declared in,
	// created on the way.
	return func(d protoreflect.Descriptor) *jsonObj {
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
}

// protosAddType returns the function that adds a type, its parent message
// and the types its fields reach to the JSON descriptors under nest. It
// records each message in msgs and each type in done.
func protosAddType(feats *features, done map[string]bool, msgs *[]protoreflect.MessageDescriptor, nest func(d protoreflect.Descriptor) *jsonObj) func(d protoreflect.Descriptor) error {
	var addType func(d protoreflect.Descriptor) error
	addType = func(d protoreflect.Descriptor) error {
		full := string(d.FullName())
		if done[full] {
			return nil
		}
		done[full] = true
		if isEdition, err := feats.Edition(d.ParentFile().Path()); err != nil {
			return err
		} else if isEdition {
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
			*msgs = append(*msgs, t)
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
				ff, err := feats.Field(fd.ParentFile().Path(), string(fd.FullName()))
				if err != nil {
					return err
				}
				if ff.ProtoOptional {
					opts.set("proto3_optional", true)
				}
				if fd.IsList() && !fd.IsMap() && ff.Expanded && isPackable(fd) {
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
	return addType
}
