// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package ir

// descriptors.go is the SDK's "descriptors" refusal.

import (
	"fmt"
	"path"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

// checkDescriptors is the SDK's "descriptors" refusal: protogen must accept the
// files of the selected services, so a Go package that is named inconsistently
// is refused in every mode. It is a check only; nothing of protogen is kept.
func (b *builder) checkDescriptors(files []*descriptorpb.FileDescriptorProto) error {
	gen := map[string]bool{}
	for _, sd := range b.services {
		gen[sd.ParentFile().Path()] = true
	}
	req := &pluginpb.CodeGeneratorRequest{}
	for _, f := range files {
		f = proto.Clone(f).(*descriptorpb.FileDescriptorProto)
		if f.GetOptions().GetGoPackage() == "" {
			// protogen insists on a Go package; this one is never emitted.
			if f.Options == nil {
				f.Options = &descriptorpb.FileOptions{}
			}
			f.Options.GoPackage = proto.String("sdk.invalid/" + path.Dir(f.GetName()) + ";p")
		}
		req.ProtoFile = append(req.ProtoFile, f)
		if gen[f.GetName()] {
			req.FileToGenerate = append(req.FileToGenerate, f.GetName())
		}
	}
	if _, err := (protogen.Options{}).New(req); err != nil {
		return fmt.Errorf("sdk: descriptors: %w", err)
	}
	return nil
}
