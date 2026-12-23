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
