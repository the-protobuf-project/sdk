// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

import (
	"fmt"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/gonames"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/pluginpb"
)

// readNames fills the typeSet's Go names from kiln's gonames, which names
// what protoc-gen-go writes for the rewritten request without protogen (a
// test holds the two equal on every case). files are the request's files, in
// dependency order, with their comments.
func (ts *typeSet) readNames(req *pluginpb.CodeGeneratorRequest, files []protoreflect.FileDescriptor) error {
	names, err := gonames.New(req)
	if err != nil {
		return err
	}
	ts.names = names
	ts.files = new(protoregistry.Files)
	var enums func(es protoreflect.EnumDescriptors)
	enums = func(es protoreflect.EnumDescriptors) {
		for i := 0; i < es.Len(); i++ {
			ts.goName[string(es.Get(i).FullName())] = names.Enum(es.Get(i))
		}
	}
	var msgs func(ms protoreflect.MessageDescriptors)
	msgs = func(ms protoreflect.MessageDescriptors) {
		for i := 0; i < ms.Len(); i++ {
			m := ms.Get(i)
			ts.goName[string(m.FullName())] = names.Message(m)
			enums(m.Enums())
			msgs(m.Messages())
		}
	}
	for _, fd := range files {
		if err := ts.files.RegisterFile(fd); err != nil {
			return err
		}
		f, ok := names.File(fd.Path())
		if !ok {
			return fmt.Errorf("no Go package for %s", fd.Path())
		}
		ts.pkgName[f.ImportPath] = f.PackageName
		enums(fd.Enums())
		msgs(fd.Messages())
	}
	return nil
}

// message is the descriptor of a message by full name, or nil.
func (g *gen) message(full string) protoreflect.MessageDescriptor {
	d, err := g.types.files.FindDescriptorByName(protoreflect.FullName(full))
	if err != nil {
		return nil
	}
	m, _ := d.(protoreflect.MessageDescriptor)
	return m
}

// fieldByName is the field of m called name, or nil.
func fieldByName(m protoreflect.MessageDescriptor, name string) protoreflect.FieldDescriptor {
	return m.Fields().ByName(protoreflect.Name(name))
}

// field is a field's Go name; its getter is "Get" and that.
func (g *gen) field(f protoreflect.FieldDescriptor) string { return g.types.names.Field(f) }

// leading is a field's leading comment as protogen prints it: each line
// after "//".
func leading(f protoreflect.FieldDescriptor) string {
	c := f.ParentFile().SourceLocations().ByDescriptor(f).LeadingComments
	if c == "" {
		return ""
	}
	var b strings.Builder
	for _, l := range strings.Split(strings.TrimSuffix(c, "\n"), "\n") {
		b.WriteString("//" + l + "\n")
	}
	return b.String()
}
