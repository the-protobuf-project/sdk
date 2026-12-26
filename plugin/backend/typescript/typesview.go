// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

import (
	"sort"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/sdk/plugin/ir"
)

// typesView fills the messages and enums.
func (g *gen) typesView(v *sdkView) {
	irMsg := map[string]*ir.Message{}
	for _, m := range g.api.Messages {
		irMsg[m.FullName] = m
	}
	for _, m := range g.api.Messages {
		if m.MapEntry {
			continue
		}
		md := g.types.message(m.FullName)
		if md == nil {
			continue
		}
		mv := g.msgView(md, m)
		v.Messages = append(v.Messages, mv)
	}
	sort.SliceStable(v.Messages, func(i, j int) bool { return v.Messages[i].Name < v.Messages[j].Name })
	for _, e := range g.api.Enums {
		ev := &enumView{Name: g.types.tsName(e.FullName), Full: e.FullName, Doc: strings.TrimSpace(e.Doc), Deprecated: e.Deprecated}
		for _, val := range e.Values {
			ev.Values = append(ev.Values, enumValueView{Name: val.Name, Number: val.Number, Doc: strings.TrimSpace(val.Doc)})
		}
		v.Enums = append(v.Enums, ev)
	}
	sort.SliceStable(v.Enums, func(i, j int) bool { return v.Enums[i].Name < v.Enums[j].Name })
	for _, d := range g.types.google {
		full := string(d.FullName())
		switch t := d.(type) {
		case protoreflect.MessageDescriptor:
			if t.IsMapEntry() {
				continue
			}
			if sp, ok := wkt[full]; ok {
				v.Google = append(v.Google, &msgView{Name: g.types.tsName(full), Full: full, Special: sp, Refs: g.types.name})
				continue
			}
			v.Google = append(v.Google, g.msgView(t, nil))
		case protoreflect.EnumDescriptor:
			if sp, ok := wkt[full]; ok {
				v.Google = append(v.Google, &msgView{Name: g.types.tsName(full), Full: full, Special: sp, Refs: g.types.name})
				continue
			}
			ev := &enumView{Name: g.types.tsName(full), Full: full, Doc: descComment(t)}
			for i := 0; i < t.Values().Len(); i++ {
				val := t.Values().Get(i)
				ev.Values = append(ev.Values, enumValueView{Name: string(val.Name()), Number: int(val.Number()), Doc: descComment(val)})
			}
			v.GEnums = append(v.GEnums, ev)
		}
	}
}

// msgView is a message for types.ts; m is its IR message (docs, field
// behaviors), nil for a google.* one.
func (g *gen) msgView(md protoreflect.MessageDescriptor, m *ir.Message) *msgView {
	full := string(md.FullName())
	mv := &msgView{Name: g.types.tsName(full), Full: full}
	if m != nil {
		mv.Doc, mv.Deprecated, mv.Resource = strings.TrimSpace(m.Doc), m.Deprecated, m.Resource
		if r := g.api.Resource(m.Resource); r != nil {
			mv.Patterns = r.Patterns
		}
	} else {
		mv.Doc = descComment(md)
	}
	for i := 0; i < md.Fields().Len(); i++ {
		fd := md.Fields().Get(i)
		typ, opt := g.types.fieldType(fd)
		fv := &fieldView{Name: jsName(string(fd.Name())), Proto: string(fd.Name()), Type: typ, Optional: opt}
		if m != nil {
			if f := m.Field(string(fd.Name())); f != nil {
				fv.Doc, fv.Deprecated = strings.TrimSpace(f.Doc), f.Deprecated
				for _, b := range f.Behaviors {
					if n := behaviorNote(b); n != "" {
						fv.Notes = append(fv.Notes, n)
					}
				}
			}
		} else {
			fv.Doc = descComment(fd)
		}
		mv.Fields = append(mv.Fields, fv)
	}
	for i := 0; i < md.Oneofs().Len(); i++ {
		o := md.Oneofs().Get(i)
		if o.IsSynthetic() {
			continue
		}
		ov := &oneofView{Name: jsName(string(o.Name()))}
		for j := 0; j < o.Fields().Len(); j++ {
			ov.Cases = append(ov.Cases, jsName(string(o.Fields().Get(j).Name())))
		}
		mv.Oneofs = append(mv.Oneofs, ov)
	}
	return mv
}

func behaviorNote(b string) string {
	switch b {
	case "REQUIRED":
		return "Required."
	case "OUTPUT_ONLY":
		return "Output only: set by the server."
	case "INPUT_ONLY":
		return "Input only: not returned."
	case "IMMUTABLE":
		return "Immutable once set."
	case "IDENTIFIER":
		return "The resource's name."
	}
	return ""
}

// descComment is a descriptor's leading comment, when the descriptors
// carry source info.
func descComment(d protoreflect.Descriptor) string {
	loc := d.ParentFile().SourceLocations().ByDescriptor(d)
	return strings.TrimSpace(loc.LeadingComments)
}
