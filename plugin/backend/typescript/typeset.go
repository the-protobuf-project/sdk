// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

import (
	"fmt"
	"sort"
	"strings"

	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/sdk/plugin/config"
	"github.com/the-protobuf-project/sdk/plugin/ir"
)

func newTypeSet(api *ir.API, req *pluginpb.CodeGeneratorRequest, cfg *config.SDK) (*typeSet, error) {
	reg, err := protodesc.FileOptions{AllowUnresolvable: true}.NewFiles(&descriptorpb.FileDescriptorSet{File: req.GetProtoFile()})
	if err != nil {
		return nil, fmt.Errorf("sdk: typescript: descriptors: %w", err)
	}
	ts := &typeSet{reg: reg, name: map[string]string{}, api: api}
	taken := map[string]bool{}
	for _, r := range (Backend{}).Reserved(cfg) {
		taken[r] = true
	}
	for _, m := range api.Messages {
		n := joinName(m.Name, m.Path)
		ts.name[m.FullName] = n
		taken[n] = true
	}
	for _, e := range api.Enums {
		n := joinName(e.Name, e.Path)
		ts.name[e.FullName] = n
		taken[n] = true
	}
	api.Walk(func(s *ir.Service) { taken[s.TypeName] = true })

	// The google.* types the API reaches: from every API message's fields,
	// then from theirs.
	seen := map[string]bool{}
	var visit func(full string)
	visit = func(full string) {
		if seen[full] || !strings.HasPrefix(full, "google.") {
			return
		}
		seen[full] = true
		d, err := reg.FindDescriptorByName(protoreflect.FullName(full))
		if err != nil {
			return
		}
		ts.google = append(ts.google, d)
		if _, ok := wkt[full]; ok {
			for _, dep := range wktDeps[full] {
				visit(dep)
			}
			return
		}
		if md, ok := d.(protoreflect.MessageDescriptor); ok {
			for _, ref := range fieldRefs(md) {
				visit(ref)
			}
		}
	}
	for _, m := range api.Messages {
		md, err := reg.FindDescriptorByName(protoreflect.FullName(m.FullName))
		if err != nil {
			return nil, fmt.Errorf("sdk: typescript: %s is not in the descriptors", m.FullName)
		}
		for _, ref := range fieldRefs(md.(protoreflect.MessageDescriptor)) {
			visit(ref)
		}
	}
	sort.Slice(ts.google, func(i, j int) bool { return ts.google[i].FullName() < ts.google[j].FullName() })
	for _, d := range ts.google {
		full := string(d.FullName())
		if wkt[full] == "empty" {
			ts.name[full] = "Empty"
		}
		simple := joinName(nestedNames(d))
		n := simple
		if taken[n] {
			n = "Google" + simple
		}
		if taken[n] {
			n = "Google" + ir.Pascal(strings.TrimPrefix(string(d.ParentFile().Package()), "google.")) + simple
		}
		if taken[n] {
			return nil, fmt.Errorf("sdk: typescript: no free name for %s (%s and Google%s are taken)", full, simple, simple)
		}
		taken[n] = true
		ts.name[full] = n
	}
	return ts, nil
}

// joinName joins a type's name and nesting path with underscores:
// Book.State is Book_State.
func joinName(name string, path []string) string {
	return strings.Join(append([]string{name}, path...), "_")
}

// nestedNames is a descriptor's top-level name and its nesting below.
func nestedNames(d protoreflect.Descriptor) (string, []string) {
	var names []string
	for p := d; p != nil; p = p.Parent() {
		if _, ok := p.(protoreflect.FileDescriptor); ok {
			break
		}
		names = append([]string{string(p.Name())}, names...)
	}
	return names[0], names[1:]
}

// fieldRefs are the message and enum full names a message's fields name.
func fieldRefs(md protoreflect.MessageDescriptor) []string {
	var out []string
	for i := 0; i < md.Fields().Len(); i++ {
		fd := md.Fields().Get(i)
		if fd.IsMap() {
			fd = fd.MapValue()
		}
		switch {
		case fd.Message() != nil:
			out = append(out, string(fd.Message().FullName()))
		case fd.Enum() != nil:
			out = append(out, string(fd.Enum().FullName()))
		}
	}
	return out
}
