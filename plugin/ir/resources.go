// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package ir

// resources.go collects the resources from kiln's graph: type, patterns,
// singular, plural and message from the graph, parents from the fact
// aip.parents. What sdk.yaml renames and the defaults stay here.

import (
	"sort"
	"strings"

	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/the-protobuf-project/kiln/abi/go/factsv1"
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
)

// resourceDecl is where a resource is declared: facts are keyed by it.
type resourceDecl struct{ typ, file string }

func (b *builder) collectResources() error {
	k, err := b.kiln()
	if err != nil {
		return err
	}
	var decls []resourceDecl
	add := func(rd *irv1.Resource, file, msg string) {
		decls = append(decls, resourceDecl{rd.Name, file})
		r := b.resources[rd.Name]
		if r == nil {
			r = &Resource{Type: rd.Name}
			b.resources[rd.Name] = r
		}
		if len(r.Patterns) == 0 {
			r.Patterns = append([]string(nil), rd.Patterns...)
		}
		if r.Singular == "" {
			r.Singular = rd.Singular
		}
		if r.Plural == "" {
			r.Plural = rd.Plural
		}
		if msg != "" {
			r.Message = msg
			b.resourceByMsg[msg] = r.Type
		}
	}
	for _, p := range b.order {
		f := k.ir.File(p)
		if f == nil {
			continue
		}
		for i := range f.Resources {
			add(&f.Resources[i], p, "")
		}
		walkGraph(f.Messages, func(m *irv1.Message) {
			if m.Resource == nil || m.Resource.Name == "" {
				return
			}
			add(m.Resource, p, m.Name)
			r := b.resources[m.Resource.Name]
			if nf := b.nameField(m.Name); nf != "" {
				r.NameField = nf
			}
			for _, fd := range m.Fields {
				if fd.Name == m.Name+".etag" && fd.Type == "string" {
					r.EtagField = "etag"
				}
			}
		})
	}
	for _, r := range b.resources {
		sing, plur := r.Singular, r.Plural
		if sing == "" {
			_, kind, _ := strings.Cut(r.Type, "/")
			sing = Camel(kind)
		}
		if plur == "" {
			plur = Plural(sing)
		}
		b.protoNames[r.Type] = [2]string{sing, plur}
		if o, ok := b.cfg.Resources[r.Type]; ok {
			if o.Singular != "" {
				r.Singular = o.Singular
			}
			if o.Plural != "" {
				r.Plural = o.Plural
			}
		}
		if r.Singular == "" {
			_, kind, _ := strings.Cut(r.Type, "/")
			r.Singular = Camel(kind)
		}
		if r.Plural == "" {
			r.Plural = Plural(r.Singular)
		}
		if r.NameField == "" {
			r.NameField = "name"
		}
	}
	return b.collectParents(k, decls)
}

// collectParents sets each resource's parents to kiln's aip.parents, over
// every place the resource is declared, sorted.
func (b *builder) collectParents(k *kiln, decls []resourceDecl) error {
	seen := map[resourceDecl]bool{}
	for _, d := range decls {
		if seen[d] {
			continue
		}
		seen[d] = true
		var ps []factsv1.Name
		if _, err := k.fact("resource", d.typ, d.file, "aip.parents", &ps); err != nil {
			return err
		}
		r := b.resources[d.typ]
		for _, p := range ps {
			if _, ok := b.resources[p.Name]; ok && p.Name != r.Type {
				r.Parents = appendUnique(r.Parents, p.Name)
			}
		}
	}
	for _, r := range b.resources {
		sort.Strings(r.Parents)
	}
	return nil
}

// nameField is the resource's name_field. kiln's graph does not carry it
// (TEMPORARY: kiln's Resource has no name_field, see
// https://github.com/the-protobuf-project/kiln/issues/115; this comes out when
// a kiln release has Resource.name_field), so it is read from the message's
// google.api.resource option, through the request's descriptors.
func (b *builder) nameField(msg string) string {
	d, err := b.gen.Files.FindDescriptorByName(protoreflect.FullName(msg))
	if err != nil {
		return ""
	}
	md, ok := d.(protoreflect.MessageDescriptor)
	if !ok {
		return ""
	}
	opts, _ := md.Options().(*descriptorpb.MessageOptions)
	r, _ := proto.GetExtension(opts, annotations.E_Resource).(*annotations.ResourceDescriptor)
	return r.GetNameField()
}
