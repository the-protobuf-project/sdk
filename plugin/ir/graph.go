// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package ir

// graph.go is the reader of kiln's graph (irv1) and facts (factsv1) for the
// request being built. It lives in this package, not under
// protoc-gen-sdk/internal, because Go's internal rule keeps plugin/ir from
// importing there.

import (
	"fmt"

	"github.com/the-protobuf-project/kiln/abi/go/factsv1"
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
)

// kiln is kiln's output for every file of the request.
type kiln struct {
	ir    *irv1.Document
	facts *factsv1.Document
	nodes map[factsv1.Name]*factsv1.Node
}

// kiln returns kiln's graph and facts, reading them on first use.
func (b *builder) kiln() (*kiln, error) {
	if b.k != nil {
		return b.k, nil
	}
	g, err := b.graph()
	if err != nil {
		return nil, err
	}
	doc, err := g.IR()
	if err != nil {
		return nil, fmt.Errorf("sdk: kiln: %w", err)
	}
	facts, err := g.Facts()
	if err != nil {
		return nil, fmt.Errorf("sdk: kiln: %w", err)
	}
	b.k = &kiln{ir: doc, facts: facts, nodes: facts.Index()}
	return b.k, nil
}

// fact decodes the fact key of a declaration into v. A declaration or a fact
// kiln does not have leaves v alone and reports false.
func (k *kiln) fact(kind, name, file, key string, v any) (bool, error) {
	n := k.nodes[factsv1.Name{Kind: kind, Name: name, File: file}]
	if n == nil {
		return false, nil
	}
	f, ok := n.Facts[key]
	if !ok {
		return false, nil
	}
	if err := f.Decode(v); err != nil {
		return false, fmt.Errorf("sdk: kiln fact %s of %s: %w", key, name, err)
	}
	return true, nil
}

// walkGraph calls fn for each message and, after it, those nested in it.
func walkGraph(ms []irv1.Message, fn func(*irv1.Message)) {
	for i := range ms {
		fn(&ms[i])
		walkGraph(ms[i].Messages, fn)
	}
}
