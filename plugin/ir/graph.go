// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package ir

// graph.go is the reader of kiln's graph (irv1) and facts (factsv1) for the
// request being built. It lives in this package, not under
// protoc-gen-sdk/internal, because Go's internal rule keeps plugin/ir from
// importing there.

import (
	"fmt"
	"strings"

	"google.golang.org/protobuf/encoding/protowire"

	"github.com/the-protobuf-project/kiln/abi/go/factsv1"
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"
)

// kiln is kiln's output for every file of the request.
type kiln struct {
	gen   *plugin.Gen
	ir    *irv1.Document
	facts *factsv1.Document
	nodes map[factsv1.Name]*factsv1.Node
	// methods, msgs, enums and services index the graph by full name; files
	// by path; fileOf gives the path of the file that declares a message,
	// an enum or a method.
	methods  map[string]*irv1.Method
	msgs     map[string]*irv1.Message
	enums    map[string]*irv1.Enum
	services map[string]*irv1.Service
	files    map[string]*irv1.File
	fileOf   map[string]string
	names    map[string]bool // every declared name, made by declares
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
	k := &kiln{ir: doc, facts: facts, nodes: facts.Index(),
		methods: map[string]*irv1.Method{}, msgs: map[string]*irv1.Message{},
		enums: map[string]*irv1.Enum{}, services: map[string]*irv1.Service{},
		files: map[string]*irv1.File{}, fileOf: map[string]string{}}
	for i := range doc.Files {
		f := &doc.Files[i]
		k.files[f.Name] = f
		for j := range f.Services {
			s := &f.Services[j]
			k.services[s.Name], k.fileOf[s.Name] = s, f.Name
			for l := range s.Methods {
				k.methods[s.Methods[l].Name] = &s.Methods[l]
				k.fileOf[s.Methods[l].Name] = f.Name
			}
		}
		walkGraph(f.Messages, func(m *irv1.Message) { k.msgs[m.Name], k.fileOf[m.Name] = m, f.Name })
		walkEnums(f, func(e *irv1.Enum) { k.enums[e.Name], k.fileOf[e.Name] = e, f.Name })
	}
	for _, f := range g.Request.GetProtoFile() {
		b.order = append(b.order, f.GetName())
	}
	k.gen = g
	b.k = k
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

// lastName is the last part of a full name: a field's own name.
func lastName(full string) string {
	if i := strings.LastIndexByte(full, '.'); i >= 0 {
		return full[i+1:]
	}
	return full
}

// fieldNamed is the field of m with that own name.
func fieldNamed(m *irv1.Message, name string) *irv1.Field {
	for i := range m.Fields {
		if lastName(m.Fields[i].Name) == name {
			return &m.Fields[i]
		}
	}
	return nil
}

// walkGraph calls fn for each message and, after it, those nested in it.
func walkGraph(ms []irv1.Message, fn func(*irv1.Message)) {
	for i := range ms {
		fn(&ms[i])
		walkGraph(ms[i].Messages, fn)
	}
}

// isDeprecated is the deprecated option of a node; kiln keeps the value as
// the wire bytes of the bool.
func isDeprecated(n *irv1.Node) bool {
	for _, o := range n.Options {
		if o.Name == "deprecated" {
			v, l := protowire.ConsumeVarint(o.Value)
			return l > 0 && v != 0
		}
	}
	return false
}
