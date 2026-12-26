// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator

// descriptors.go is the SDK's "descriptors" refusals: what only the
// request's descriptors can tell.

import (
	"fmt"
	"path"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

// checkLink refuses a request whose files do not link: two files that declare
// one name, say, which happens when a reference image repeats a file of the
// input under another path.
func checkLink(req *pluginpb.CodeGeneratorRequest) error {
	if _, err := protodesc.NewFiles(&descriptorpb.FileDescriptorSet{File: req.GetProtoFile()}); err != nil {
		return fmt.Errorf("sdk: descriptors: %w", err)
	}
	return nil
}

// checkProtogen is the SDK's "descriptors" refusal: protogen must accept the
// files of the selected services (paths), so a Go package that is named
// inconsistently is refused in every mode. It is a check only; nothing of
// protogen is kept.
func checkProtogen(req *pluginpb.CodeGeneratorRequest, paths []string) error {
	gen := map[string]bool{}
	for _, p := range paths {
		gen[p] = true
	}
	r := &pluginpb.CodeGeneratorRequest{}
	for _, f := range req.GetProtoFile() {
		f = proto.Clone(f).(*descriptorpb.FileDescriptorProto)
		if f.GetOptions().GetGoPackage() == "" {
			// protogen insists on a Go package; this one is never emitted.
			if f.Options == nil {
				f.Options = &descriptorpb.FileOptions{}
			}
			f.Options.GoPackage = proto.String("sdk.invalid/" + path.Dir(f.GetName()) + ";p")
		}
		r.ProtoFile = append(r.ProtoFile, f)
		if gen[f.GetName()] {
			r.FileToGenerate = append(r.FileToGenerate, f.GetName())
		}
	}
	if _, err := (protogen.Options{}).New(r); err != nil {
		return fmt.Errorf("sdk: descriptors: %w", err)
	}
	return nil
}
