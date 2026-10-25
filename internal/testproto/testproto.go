// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package testproto compiles a directory of .proto files in process into
// the CodeGeneratorRequest buf would hand protoc-gen-sdk, for tests: no buf
// or protoc on PATH. google/api/* and the well-known types come from the
// descriptors linked into the test binary.
package testproto

import (
	"context"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"

	"github.com/bufbuild/protocompile"
	"github.com/bufbuild/protocompile/linker"
	_ "google.golang.org/genproto/googleapis/api/annotations" // google/api/*.proto
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

// Request compiles every .proto under dir, resolving imports there and in
// importDirs (stand-ins for BSR dependencies); toGenerate are the files to
// generate (paths relative to dir); parameter is the plugin parameter.
func Request(dir string, importDirs []string, toGenerate []string, parameter string) (*pluginpb.CodeGeneratorRequest, error) {
	var protos []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".proto") {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		protos = append(protos, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(protos)
	c := protocompile.Compiler{
		Resolver: protocompile.WithStandardImports(protocompile.CompositeResolver{
			&protocompile.SourceResolver{ImportPaths: append([]string{dir}, importDirs...)},
			registryResolver{},
		}),
		SourceInfoMode: protocompile.SourceInfoStandard,
	}
	compiled, err := c.Compile(context.Background(), protos...)
	if err != nil {
		return nil, fmt.Errorf("compile: %w", err)
	}
	seen := map[string]bool{}
	var fdps []*descriptorpb.FileDescriptorProto
	var add func(fd protoreflect.FileDescriptor) error
	add = func(fd protoreflect.FileDescriptor) error {
		if seen[fd.Path()] {
			return nil
		}
		seen[fd.Path()] = true
		for i := 0; i < fd.Imports().Len(); i++ {
			if err := add(fd.Imports().Get(i).FileDescriptor); err != nil {
				return err
			}
		}
		var fdp *descriptorpb.FileDescriptorProto
		if r, ok := fd.(linker.Result); ok {
			fdp = r.FileDescriptorProto()
		} else {
			fdp = protodesc.ToFileDescriptorProto(fd)
		}
		// Through the wire, so custom options are interned as the linked
		// extension types, as in a real protoc run.
		b, err := proto.Marshal(fdp)
		if err != nil {
			return err
		}
		out := &descriptorpb.FileDescriptorProto{}
		if err := proto.Unmarshal(b, out); err != nil {
			return err
		}
		fdps = append(fdps, out)
		return nil
	}
	for _, fd := range compiled {
		if err := add(fd); err != nil {
			return nil, err
		}
	}
	return &pluginpb.CodeGeneratorRequest{
		FileToGenerate:  toGenerate,
		Parameter:       proto.String(parameter),
		ProtoFile:       fdps,
		CompilerVersion: nil,
	}, nil
}

type registryResolver struct{}

func (registryResolver) FindFileByPath(path string) (protocompile.SearchResult, error) {
	fd, err := protoregistry.GlobalFiles.FindFileByPath(path)
	if err != nil {
		return protocompile.SearchResult{}, err
	}
	return protocompile.SearchResult{Desc: fd}, nil
}
