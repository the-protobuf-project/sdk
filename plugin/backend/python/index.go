// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package python

import "google.golang.org/protobuf/types/descriptorpb"

// indexProtoFiles records where every message and enum of the request is
// declared.
func (g *gen) indexProtoFiles() {
	g.protoFiles = map[string]protoDecl{}
	for _, f := range g.in.Request.GetProtoFile() {
		d := protoDecl{file: f.GetName(), pkg: f.GetPackage()}
		prefix := f.GetPackage()
		for _, e := range f.GetEnumType() {
			g.protoFiles[join(prefix, e.GetName())] = d
		}
		for _, m := range f.GetMessageType() {
			g.indexMessage(join(prefix, m.GetName()), m, d)
		}
	}
}

func (g *gen) indexMessage(full string, m *descriptorpb.DescriptorProto, d protoDecl) {
	g.protoFiles[full] = d
	for _, e := range m.GetEnumType() {
		g.protoFiles[full+"."+e.GetName()] = d
	}
	for _, n := range m.GetNestedType() {
		g.indexMessage(full+"."+n.GetName(), n, d)
	}
}

func join(prefix, name string) string {
	if prefix == "" {
		return name
	}
	return prefix + "." + name
}
