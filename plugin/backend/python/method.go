// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package python

import (
	"fmt"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/ir"
)

func (g *gen) methodView(sv *svcView, m *ir.Method) (*methodView, error) {
	in := g.api.Message(m.Input)
	if in == nil {
		return nil, fmt.Errorf("sdk: python: %s: request %s is not an API message", m.FullName, m.Input)
	}
	mv := &methodView{M: m, S: sv, Name: methodName(m), GAPICName: gapicSnake(m.RPC), Request: pyTypeName(in),
		Required: m.Required, Doc: strings.TrimSpace(m.Doc)}
	if m.Output != "" {
		out := g.api.Message(m.Output)
		if out == nil {
			return nil, fmt.Errorf("sdk: python: %s: response %s is not an API message", m.FullName, m.Output)
		}
		mv.Result = pyTypeName(out)
	}
	if m.HTTP != nil {
		mv.HTTP = m.HTTP.Method + " " + m.HTTP.Path
	}
	required := map[string]bool{}
	for _, r := range m.Required {
		required[r] = true
	}
	taken := map[string]bool{"request": true, "timeout": true, "max_retries": true, "metadata": true, "self": true}
	for _, f := range in.Fields {
		hint, err := g.fieldHint(f)
		if err != nil {
			return nil, fmt.Errorf("sdk: python: %s: %w", m.FullName, err)
		}
		attr := fieldAttr(f.Name)
		arg := ident(attr)
		if taken[arg] {
			arg += "_"
		}
		taken[arg] = true
		mv.Params = append(mv.Params, &paramView{Arg: arg, Attr: attr, Proto: f.Name, Hint: hint, Required: required[f.Name],
			Doc: firstSentence(f.Doc), Sample: g.sample(f, m)})
	}
	var sargs []string
	for _, p := range mv.Params {
		if p.Required {
			sargs = append(sargs, p.Arg+"="+p.Sample)
		}
	}
	mv.SampleArgs = strings.Join(sargs, ", ")
	mv.SampleArgList = sargs
	if p := m.Pagination; p != nil {
		mv.Paged = true
		mv.ItemsAttr = fieldAttr(p.ItemsField)
		mv.TokenAttr = fieldAttr(p.PageTokenField)
		mv.NextAttr = fieldAttr(p.NextPageTokenField)
		if p.ItemIsMessage {
			if im := g.api.Message(p.ItemType); im != nil {
				mv.Item = pyTypeName(im)
				mv.ItemSample = mv.Item + "()"
			} else {
				mv.Item = "Any"
			}
		} else {
			mv.Item = scalarHint(p.ItemType)
			mv.ItemSample = map[string]string{"str": `"x"`, "int": "1", "float": "1.0", "bool": "True", "bytes": `b"x"`}[mv.Item]
		}
	}
	return mv, nil
}
