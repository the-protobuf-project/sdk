// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rust

import (
	"fmt"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/ir"
)

func (g *gen) methodView(sv *svcView, m *ir.Method) (*methodView, error) {
	in := g.api.Message(m.Input)
	if in == nil {
		return nil, fmt.Errorf("sdk: rust: %s: request %s is not an API message", m.FullName, m.Input)
	}
	mv := &methodView{M: m, S: sv, Name: methodName(m), GAPICName: rustSnake(m.RPC), Request: rustTypeName(in),
		Doc: strings.TrimSpace(m.Doc), Result: "()", Empty: true}
	path := strings.NewReplacer("client.", "", "()", "", ".", "_", "r#", "").Replace(sv.Access)
	mv.TestName = path + "_" + strings.TrimPrefix(mv.Name, "r#")
	if m.Output != "" {
		out := g.api.Message(m.Output)
		if out == nil {
			return nil, fmt.Errorf("sdk: rust: %s: response %s is not an API message", m.FullName, m.Output)
		}
		mv.Result, mv.Empty = rustTypeName(out), false
	}
	if m.HTTP != nil {
		mv.HTTP = m.HTTP.Method + " " + m.HTTP.Path
	}
	fields := map[string]*ir.Field{}
	for _, f := range in.Fields {
		fields[f.Name] = f
	}
	var setters []string
	for _, name := range m.Required {
		f := fields[name]
		if f == nil || f.Oneof != "" {
			// A nested path ("shelf.name") or a oneof member: the server
			// checks it.
			continue
		}
		mv.Required = append(mv.Required, &requiredView{Field: rustSnake(f.Name), Proto: f.Name})
		setters = append(setters, ".set_"+strings.TrimSuffix(rustSnakeNoMangling(f.Name), "_")+"("+g.sample(f, m)+")")
	}
	mv.Sample = mv.Request + "::new()" + strings.Join(setters, "")
	if p := m.Pagination; p != nil {
		mv.Paged = true
		if p.ItemIsMessage {
			im := g.api.Message(p.ItemType)
			if im == nil {
				return nil, fmt.Errorf("sdk: rust: %s: page item %s is not an API message", m.FullName, p.ItemType)
			}
			mv.Item = rustTypeName(im)
		} else {
			mv.Item = scalarType(p.ItemType)
		}
	}
	return mv, nil
}
