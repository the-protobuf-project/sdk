// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package python

// resources.go adapts the request GAPIC Python gets to the AIP-123/AIP-124
// pattern where a package declares another package's resource type with a
// file-level google.api.resource_definition rather than importing it.
//
// GAPIC Python gathers the resources of every file in the request into one
// map, first file first. When the declaring file comes before the file of
// the real resource message, a service using that message sees two
// resources of one type and refuses: "Namespace collision detected for
// resource type". The definition adds nothing once the message is in the
// request, so it is dropped from GAPIC's copy of the request.

import (
	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

// dropDefinedResourceDefinitions removes, from every file of req, the
// file-level resource definitions whose type a message in req defines.
func dropDefinedResourceDefinitions(req *pluginpb.CodeGeneratorRequest) {
	defined := map[string]bool{}
	var walk func([]*descriptorpb.DescriptorProto)
	walk = func(msgs []*descriptorpb.DescriptorProto) {
		for _, m := range msgs {
			if m.GetOptions() != nil {
				if r, _ := proto.GetExtension(m.GetOptions(), annotations.E_Resource).(*annotations.ResourceDescriptor); r.GetType() != "" {
					defined[r.GetType()] = true
				}
			}
			walk(m.GetNestedType())
		}
	}
	for _, f := range req.GetProtoFile() {
		walk(f.GetMessageType())
	}
	for _, f := range req.GetProtoFile() {
		opts := f.GetOptions()
		if opts == nil || !proto.HasExtension(opts, annotations.E_ResourceDefinition) {
			continue
		}
		defs, _ := proto.GetExtension(opts, annotations.E_ResourceDefinition).([]*annotations.ResourceDescriptor)
		var keep []*annotations.ResourceDescriptor
		for _, d := range defs {
			if !defined[d.GetType()] {
				keep = append(keep, d)
			}
		}
		if len(keep) == len(defs) {
			continue
		}
		if len(keep) == 0 {
			proto.ClearExtension(opts, annotations.E_ResourceDefinition)
			continue
		}
		proto.SetExtension(opts, annotations.E_ResourceDefinition, keep)
	}
}
