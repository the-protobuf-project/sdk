// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rust

// protoc.go is the protoc that librarian runs.
//
// librarian, the Rust GAPIC generator, is not a protoc plugin: it compiles
// .proto sources itself, calling `protoc --descriptor_set_out` (and, for the
// prost types of gRPC methods, prost-build calls `protoc -o`). A protoc
// plugin has no sources, only the descriptors buf compiled. So the backend
// puts protoc-gen-sdk itself on librarian's PATH under the name protoc: run
// as protoc with ProtocEnv set, it answers every descriptor-set request from
// the CodeGeneratorRequest's files, never parsing a .proto file. The
// sources librarian scans for are written as placeholders.
//
// Answering from buf's descriptors, rather than printing them back to
// .proto text for a real protoc, keeps them exactly as buf compiled them:
// options, source info and all.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
)

// ProtocEnv names the FileDescriptorSet the protoc stand-in answers from.
const ProtocEnv = "PROTOC_GEN_SDK_DESCRIPTORS"

// IsProtoc reports whether the process was started as the protoc
// stand-in: under the name protoc, with ProtocEnv set.
func IsProtoc(argv0 string) bool {
	name := strings.TrimSuffix(filepath.Base(argv0), ".exe")
	return name == "protoc" && os.Getenv(ProtocEnv) != ""
}

// RunProtoc is the stand-in's main: it writes the descriptor set of the
// requested files and their imports to --descriptor_set_out (or -o), and
// answers --version.
func RunProtoc(args []string) error {
	var out string
	var includes, files []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		next := func() (string, error) {
			if i+1 >= len(args) {
				return "", fmt.Errorf("protoc: %s needs a value", a)
			}
			i++
			return args[i], nil
		}
		var err error
		switch {
		case a == "--version":
			fmt.Println("libprotoc 33.2")
			return nil
		case a == "--descriptor_set_out" || a == "-o":
			out, err = next()
		case strings.HasPrefix(a, "--descriptor_set_out="):
			out = strings.TrimPrefix(a, "--descriptor_set_out=")
		case strings.HasPrefix(a, "-o"):
			out = strings.TrimPrefix(a, "-o")
		case a == "--proto_path" || a == "-I":
			var p string
			p, err = next()
			includes = append(includes, p)
		case strings.HasPrefix(a, "--proto_path="):
			includes = append(includes, strings.TrimPrefix(a, "--proto_path="))
		case strings.HasPrefix(a, "-I"):
			includes = append(includes, strings.TrimPrefix(a, "-I"))
		case strings.HasPrefix(a, "-"):
			// --include_imports, --include_source_info, --retain_options:
			// the set always has all three.
		default:
			files = append(files, a)
		}
		if err != nil {
			return err
		}
	}
	if out == "" {
		return errors.New("protoc: protoc-gen-sdk only answers --descriptor_set_out (-o)")
	}
	b, err := os.ReadFile(os.Getenv(ProtocEnv))
	if err != nil {
		return fmt.Errorf("protoc: %w", err)
	}
	all := &descriptorpb.FileDescriptorSet{}
	if err := proto.Unmarshal(b, all); err != nil {
		return fmt.Errorf("protoc: %w", err)
	}
	set, err := closure(all.GetFile(), protoNames(files, includes))
	if err != nil {
		return err
	}
	b, err = proto.Marshal(&descriptorpb.FileDescriptorSet{File: set})
	if err != nil {
		return err
	}
	return os.WriteFile(out, b, 0o644)
}

// protoNames are the import names of files given on the command line: the
// path relative to the include directory it is under.
func protoNames(files, includes []string) []string {
	var out []string
	for _, f := range files {
		name := filepath.ToSlash(f)
		for _, inc := range includes {
			rel, err := filepath.Rel(inc, f)
			if err == nil && !strings.HasPrefix(rel, "..") {
				name = filepath.ToSlash(rel)
				break
			}
		}
		out = append(out, name)
	}
	return out
}

// closure is the files named and every file they import, each after its
// imports, as protoc --include_imports writes them.
func closure(all []*descriptorpb.FileDescriptorProto, names []string) ([]*descriptorpb.FileDescriptorProto, error) {
	byName := map[string]*descriptorpb.FileDescriptorProto{}
	for _, f := range all {
		byName[f.GetName()] = f
	}
	var out []*descriptorpb.FileDescriptorProto
	done := map[string]bool{}
	var visit func(name string) error
	visit = func(name string) error {
		if done[name] {
			return nil
		}
		done[name] = true
		f, ok := byName[name]
		if !ok {
			return fmt.Errorf("protoc: %s: not among the files buf compiled", name)
		}
		for _, d := range f.GetDependency() {
			if err := visit(d); err != nil {
				return err
			}
		}
		out = append(out, f)
		return nil
	}
	for _, n := range names {
		if err := visit(n); err != nil {
			return nil, err
		}
	}
	return out, nil
}
