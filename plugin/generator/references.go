// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"fmt"
	"os"
	"path/filepath"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/sdk/plugin/config"
)

// withReferences adds the files of the reference images (descriptor sets,
// `buf build <module> -o <image>`) the request does not carry, in
// dependency order: buf runs a plugin once per input, so an SDK covering
// services of several modules reads all but one from images, which are merged
// into the request before kiln's graph is made for it.
func withReferences(req *pluginpb.CodeGeneratorRequest, cfg *config.SDK, p Params) (*pluginpb.CodeGeneratorRequest, error) {
	paths := p.References
	if len(paths) == 0 {
		for _, r := range cfg.Source.References {
			img := r.Image
			if !filepath.IsAbs(img) {
				img = filepath.Join(cfg.Dir, img)
			}
			paths = append(paths, img)
		}
	}
	if len(paths) == 0 {
		return req, nil
	}
	have := map[string]*descriptorpb.FileDescriptorProto{}
	var order []string
	for _, f := range req.GetProtoFile() {
		have[f.GetName()] = f
		order = append(order, f.GetName())
	}
	for _, path := range paths {
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("sdk: reference image: %w (build it with buf build <module> -o %s)", err, path)
		}
		set := &descriptorpb.FileDescriptorSet{}
		if err := proto.Unmarshal(b, set); err != nil {
			return nil, fmt.Errorf("sdk: reference image %s: %w", path, err)
		}
		for _, f := range set.GetFile() {
			if _, ok := have[f.GetName()]; !ok {
				have[f.GetName()] = f
				order = append(order, f.GetName())
			}
		}
	}
	// Topological order: every file after its dependencies.
	out := proto.Clone(req).(*pluginpb.CodeGeneratorRequest)
	out.ProtoFile = nil
	done := map[string]bool{}
	var visit func(name string) error
	visit = func(name string) error {
		if done[name] {
			return nil
		}
		f, ok := have[name]
		if !ok {
			return fmt.Errorf("sdk: %s is imported but in neither the input nor a reference image", name)
		}
		done[name] = true
		for _, d := range f.GetDependency() {
			if err := visit(d); err != nil {
				return err
			}
		}
		out.ProtoFile = append(out.ProtoFile, f)
		return nil
	}
	for _, name := range order {
		if err := visit(name); err != nil {
			return nil, err
		}
	}
	return out, nil
}
