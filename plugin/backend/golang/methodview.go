// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

import (
	"fmt"
	"strings"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/sdk/plugin/ir"
)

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
