// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package ir

// paging.go recognizes a paged method. kiln's aip.pagination covers AIP-158's
// names; the SDK accepts more (max_results, a uint32 page size) and refuses a
// map as items, so its rule runs, on the graph's fields, where kiln has none.

import (
	"github.com/the-protobuf-project/kiln/abi/go/factsv1"
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
)

// pagingFact is the value of aip.pagination.
type pagingFact struct {
	Items         *factsv1.Name `json:"items"`
	NextPageToken *factsv1.Name `json:"next_page_token"`
	PageSize      *factsv1.Name `json:"page_size"`
	PageToken     *factsv1.Name `json:"page_token"`
}

func (b *builder) pagination(k *kiln, gm *irv1.Method, kf *pagingFact) *Pagination {
	in, out := k.msgs[gm.Input], k.msgs[gm.Output]
	if in == nil || out == nil || gm.ServerStreaming || gm.ClientStreaming {
		return nil
	}
	var size, tok, next, items *irv1.Field
	if kf != nil && kf.Items != nil && kf.PageSize != nil && kf.PageToken != nil && kf.NextPageToken != nil {
		size, tok = fieldNamed(in, lastName(kf.PageSize.Name)), fieldNamed(in, lastName(kf.PageToken.Name))
		next, items = fieldNamed(out, lastName(kf.NextPageToken.Name)), fieldNamed(out, lastName(kf.Items.Name))
	} else {
		size, tok, next, items = sdkPaging(in, out)
	}
	if size == nil || tok == nil || next == nil || items == nil {
		return nil
	}
	p := &Pagination{
		PageSizeField: lastName(size.Name), PageTokenField: lastName(tok.Name),
		NextPageTokenField: lastName(next.Name), ItemsField: lastName(items.Name),
		ItemType: items.Type,
	}
	if items.Type == "message" {
		p.ItemType, p.ItemIsMessage = items.TypeName, true
	}
	return p
}

// sdkPaging is the SDK's rule: page_size or max_results (int32 or uint32), a
// string page_token and next_page_token, and repeated items, the first by
// number when there are several; a map is no items.
func sdkPaging(in, out *irv1.Message) (size, tok, next, items *irv1.Field) {
	size = fieldNamed(in, "page_size")
	if size == nil {
		size = fieldNamed(in, "max_results")
	}
	tok, next = fieldNamed(in, "page_token"), fieldNamed(out, "next_page_token")
	if size == nil || tok == nil || next == nil {
		return nil, nil, nil, nil
	}
	if (size.Type != "int32" && size.Type != "uint32") || tok.Type != "string" || next.Type != "string" {
		return nil, nil, nil, nil
	}
	for i := range out.Fields {
		f := &out.Fields[i]
		if f.Cardinality != "repeated" && f.Cardinality != "map" {
			continue
		}
		if items == nil || f.Number < items.Number {
			items = f
		}
	}
	if items != nil && items.Cardinality == "map" {
		items = nil
	}
	return size, tok, next, items
}
