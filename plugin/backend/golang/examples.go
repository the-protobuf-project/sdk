// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

import (
	"strings"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/sdk/plugin/ir"
)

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
