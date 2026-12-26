// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

import (
	"github.com/the-protobuf-project/sdk/plugin/ir"
)

func (g *gen) testCases(v *sdkView) {
	for _, s := range v.All {
		for _, m := range s.Methods {
			tc := &testCase{
				Name: s.Access() + "." + m.Name, Path: m.M.GRPCPath, Access: s.Access(), Method: m.Name, Key: s.Root.Key,
				Params: m.Params, Out: m.M.OutputType, Result: m.Result != "", Paged: m.Paged, Fill: m.Fill,
			}
			if m.Paged {
				p := m.M.Pagination
				tc.ItemsField, tc.PageTokenField, tc.NextTokenField = p.ItemsField, p.PageTokenField, p.NextPageTokenField
				tc.NextTokenGo = ir.Pascal(p.NextPageTokenField)
				if out := g.message(m.Result); out != nil {
					if f := fieldByName(out, p.NextPageTokenField); f != nil {
						tc.NextTokenGo = g.field(f)
					}
				}
			}
			v.Tests = append(v.Tests, tc)
			if v.First == nil && tc.Result && !tc.Paged {
				v.First = tc
			}
			if v.Paged == nil && tc.Paged {
				v.Paged = tc
			}
			if v.Required == nil && len(m.Required) > 0 {
				r := *tc
				r.Missing = m.Required[0].Proto
				if r.Paged {
					r.Paged = false
				}
				v.Required = &r
			}
		}
	}
	if v.First != nil {
		for _, tc := range v.Tests {
			if tc.Key != v.First.Key {
				v.Other = tc
				break
			}
		}
	}
	// Other is called as a plain method; a paged one returns its page.
	if v.Other != nil && v.Other.Paged {
		o := *v.Other
		o.Paged, o.Result = false, true
		v.Other = &o
	}
}
