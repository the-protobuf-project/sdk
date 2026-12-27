// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

// types.go generates the API's messages and enums the way protoc-gen-go
// does — protoc-gen-go itself, run in process — into one Go package per
// proto package under pb/ (acme.shop.v1 becomes pb/shoppb,
// package shoppb, Google's layout), and lays out the request GAPIC is
// run on with the same go_package.
//
// Two things are rewritten on the way in, and only these:
//
//   - every API file's go_package becomes <module>/pb/<name>pb;<name>pb;
//   - imports that no field uses (option-only dependencies such as
//     buf/validate or service/v1) are dropped from the descriptors handed to
//     protoc-gen-go, so the SDK does not depend on their Go packages. The
//     options stay in the descriptors as bytes; nothing reads them at
//     runtime. GAPIC sees the descriptors unpruned.

import (
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/gonames"
	"google.golang.org/protobuf/cmd/protoc-gen-go/internal_gengo"
	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/sdk/plugin/ir"
)

// typeSet is the result of preparing the protobuf packages.
type typeSet struct {
	// plugin is protogen's view of the rewritten request: the Go identifier
	// and import path of every message and enum.
	plugin *protogen.Plugin
	// goName maps a message or enum full name to its Go identifier.
	goName map[string]gonames.Ident
	// names gives the Go names of the rewritten request; files holds its
	// descriptors (with their comments).
	names *gonames.Names
	files *protoregistry.Files
	// pkgName maps an import path to the package name it declares.
	pkgName map[string]string
	// gapicReq is the request GAPIC is run on: go_package rewritten, no
	// imports pruned.
	gapicReq *pluginpb.CodeGeneratorRequest
	// pbPkg maps a proto package to its Go package's short name
	// ("allocation", for pb/shoppb and internal/gapic/allocation).
	pbPkg  map[string]string
	module string
}

// pbImportPath is the import path of a proto package's message package.
func (ts *typeSet) pbImportPath(protoPkg string) string {
	return ts.module + "/pb/" + ts.pbPkg[protoPkg] + "pb"
}

var versionSeg = regexp.MustCompile(`^v\d+`)

// shortNames gives every proto package a short Go name: its last
// non-version element ("allocation" for acme.shop.v1), widened
// with earlier elements when two packages would share one.
func shortNames(pkgs []string) map[string]string {
	sort.Strings(pkgs)
	out := map[string]string{}
	taken := map[string]bool{}
	for _, pp := range pkgs {
		segs := strings.Split(pp, ".")
		if n := len(segs); n > 1 && versionSeg.MatchString(segs[n-1]) {
			segs = segs[:n-1]
		}
		name := ""
		for i := len(segs) - 1; i >= 0; i-- {
			name = strings.ToLower(strings.ReplaceAll(segs[i], "_", "")) + name
			if !taken[name] {
				break
			}
		}
		taken[name] = true
		out[pp] = name
	}
	return out
}

// prepareTypes rewrites the request and builds the protogen plugin.
func prepareTypes(api *ir.API, req *pluginpb.CodeGeneratorRequest, module string) (*typeSet, error) {
	apiFile := map[string]string{} // path -> proto package
	for _, f := range api.Files {
		apiFile[f.Path] = f.Package
	}
	for _, s := range api.Services {
		apiFile[s.File] = s.Package
	}
	var pkgs []string
	seen := map[string]bool{}
	for _, p := range apiFile {
		if !seen[p] {
			seen[p] = true
			pkgs = append(pkgs, p)
		}
	}
	ts := &typeSet{goName: map[string]gonames.Ident{}, pkgName: map[string]string{}, pbPkg: shortNames(pkgs), module: module}
	out := &pluginpb.CodeGeneratorRequest{CompilerVersion: req.GetCompilerVersion()} // cleared below, after gapicReq is cloned
	byPath := map[string]*descriptorpb.FileDescriptorProto{}
	for _, f := range req.GetProtoFile() {
		f = proto.Clone(f).(*descriptorpb.FileDescriptorProto)
		byPath[f.GetName()] = f
		if f.Options == nil {
			f.Options = &descriptorpb.FileOptions{}
		}
		if pp, ok := apiFile[f.GetName()]; ok {
			f.Options.GoPackage = proto.String(ts.pbImportPath(pp) + ";" + ts.pbPkg[pp] + "pb")
		} else if f.GetOptions().GetGoPackage() == "" {
			// Never imported by generated code (see pruneImports); protogen
			// still wants a package for every file it loads.
			f.Options.GoPackage = proto.String(module + "/internal/unused/" + path.Dir(f.GetName()) + ";unused")
		}
		out.ProtoFile = append(out.ProtoFile, f)
	}
	for p := range apiFile {
		out.FileToGenerate = append(out.FileToGenerate, p)
	}
	sort.Strings(out.FileToGenerate)
	ts.gapicReq = proto.Clone(out).(*pluginpb.CodeGeneratorRequest)
	// protoc-gen-go prints the compiler version in the .pb.go header; protoc
	// sets it, buf and kiln do not. It sees none under every driver. GAPIC
	// keeps what the driver sent.
	out.CompilerVersion = nil
	for p := range apiFile {
		pruneImports(byPath[p], byPath)
	}
	gen, err := protogen.Options{}.New(out)
	if err != nil {
		return nil, fmt.Errorf("sdk: go: %w", err)
	}
	ts.plugin = gen
	var descs []protoreflect.FileDescriptor
	for _, f := range gen.Files {
		descs = append(descs, f.Desc)
	}
	if err := ts.readNames(out, descs); err != nil {
		return nil, fmt.Errorf("sdk: go: %w", err)
	}
	return ts, nil
}

// protoc-gen-go writes its version markers. Set once, at start: generate
// runs concurrently in tests, and a write there races with protoc-gen-go's read.
func init() { internal_gengo.GenerateVersionMarkers = true }

// generate runs protoc-gen-go over the API files (service-only files
// included, so every service descriptor is registered).
func (ts *typeSet) generate(api *ir.API) ([]genFile, error) {
	for _, p := range ts.plugin.Request.FileToGenerate {
		pf := ts.plugin.FilesByPath[p]
		if pf == nil {
			return nil, fmt.Errorf("sdk: go: %s missing from the request", p)
		}
		base := strings.TrimSuffix(path.Base(p), ".proto")
		pf.GeneratedFilenamePrefix = "pb/" + string(pf.GoPackageName) + "/" + base
		internal_gengo.GenerateFile(ts.plugin, pf)
	}
	resp := ts.plugin.Response()
	if resp.Error != nil {
		return nil, fmt.Errorf("sdk: go: protoc-gen-go: %s", resp.GetError())
	}
	var out []genFile
	for _, f := range resp.File {
		out = append(out, genFile{path: f.GetName(), content: []byte(f.GetContent())})
	}
	return out, nil
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}
