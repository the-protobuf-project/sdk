// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package python

import (
	"testing"

	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

// TestDropDefinedResourceDefinitions: a file-level definition of a type a
// message (nested ones too) defines is dropped; any other definition stays.
func TestDropDefinedResourceDefinitions(t *testing.T) {
	resource := func(typ string) *descriptorpb.MessageOptions {
		o := &descriptorpb.MessageOptions{}
		proto.SetExtension(o, annotations.E_Resource, &annotations.ResourceDescriptor{Type: typ})
		return o
	}
	definitions := func(types ...string) *descriptorpb.FileOptions {
		var defs []*annotations.ResourceDescriptor
		for _, typ := range types {
			defs = append(defs, &annotations.ResourceDescriptor{Type: typ})
		}
		o := &descriptorpb.FileOptions{}
		proto.SetExtension(o, annotations.E_ResourceDefinition, defs)
		return o
	}
	dispatch := &descriptorpb.FileDescriptorProto{
		Name:    proto.String("acme/dispatch/v1/dispatch.proto"),
		Options: definitions("fleet.acme.example/Robot", "fleet.acme.example/Dock", "fleet.acme.example/RobotTask"),
	}
	other := &descriptorpb.FileDescriptorProto{
		Name:    proto.String("acme/other/v1/other.proto"),
		Options: definitions("fleet.acme.example/Robot"),
	}
	fleet := &descriptorpb.FileDescriptorProto{
		Name: proto.String("acme/fleet/v1/fleet.proto"),
		MessageType: []*descriptorpb.DescriptorProto{{
			Name:    proto.String("Robot"),
			Options: resource("fleet.acme.example/Robot"),
			NestedType: []*descriptorpb.DescriptorProto{{
				Name:    proto.String("RobotTask"),
				Options: resource("fleet.acme.example/RobotTask"),
			}},
		}},
	}
	req := &pluginpb.CodeGeneratorRequest{ProtoFile: []*descriptorpb.FileDescriptorProto{dispatch, other, fleet}}
	dropDefinedResourceDefinitions(req)

	got := func(f *descriptorpb.FileDescriptorProto) []string {
		defs, _ := proto.GetExtension(f.GetOptions(), annotations.E_ResourceDefinition).([]*annotations.ResourceDescriptor)
		var out []string
		for _, d := range defs {
			out = append(out, d.GetType())
		}
		return out
	}
	if g := got(dispatch); len(g) != 1 || g[0] != "fleet.acme.example/Dock" {
		t.Errorf("dispatch.proto keeps %v, want [fleet.acme.example/Dock]", g)
	}
	if proto.HasExtension(other.GetOptions(), annotations.E_ResourceDefinition) {
		t.Errorf("other.proto keeps %v, want none", got(other))
	}
	if r, _ := proto.GetExtension(fleet.MessageType[0].GetOptions(), annotations.E_Resource).(*annotations.ResourceDescriptor); r.GetType() != "fleet.acme.example/Robot" {
		t.Error("the Robot message lost its resource")
	}
}
