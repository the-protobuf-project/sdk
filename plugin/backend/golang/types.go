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

	"google.golang.org/protobuf/cmd/protoc-gen-go/internal_gengo"
	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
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
	goName map[string]protogen.GoIdent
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
	ts := &typeSet{goName: map[string]protogen.GoIdent{}, pkgName: map[string]string{}, pbPkg: shortNames(pkgs), module: module}
	out := &pluginpb.CodeGeneratorRequest{CompilerVersion: req.GetCompilerVersion()}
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
	for p := range apiFile {
		pruneImports(byPath[p], byPath)
	}
	gen, err := protogen.Options{}.New(out)
	if err != nil {
		return nil, fmt.Errorf("sdk: go: %w", err)
	}
	ts.plugin = gen
	for _, f := range gen.Files {
		ts.pkgName[string(f.GoImportPath)] = string(f.GoPackageName)
		var walk func(ms []*protogen.Message)
		walk = func(ms []*protogen.Message) {
			for _, m := range ms {
				ts.goName[string(m.Desc.FullName())] = m.GoIdent
				for _, e := range m.Enums {
					ts.goName[string(e.Desc.FullName())] = e.GoIdent
				}
				walk(m.Messages)
			}
		}
		walk(f.Messages)
		for _, e := range f.Enums {
			ts.goName[string(e.Desc.FullName())] = e.GoIdent
		}
	}
	return ts, nil
}

// generate runs protoc-gen-go over the API files (service-only files
// included, so every service descriptor is registered).
func (ts *typeSet) generate(api *ir.API) ([]genFile, error) {
	internal_gengo.GenerateVersionMarkers = true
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

// pruneImports drops the imports of f that no field or method of f uses,
// recomputing the public dependency indexes.
func pruneImports(f *descriptorpb.FileDescriptorProto, byPath map[string]*descriptorpb.FileDescriptorProto) {
	used := map[string]bool{}
	var walk func(ms []*descriptorpb.DescriptorProto)
	walk = func(ms []*descriptorpb.DescriptorProto) {
		for _, m := range ms {
			for _, fd := range m.GetField() {
				if tn := fd.GetTypeName(); tn != "" {
					used[strings.TrimPrefix(tn, ".")] = true
				}
			}
			walk(m.GetNestedType())
		}
	}
	walk(f.GetMessageType())
	for _, s := range f.GetService() {
		for _, m := range s.GetMethod() {
			used[strings.TrimPrefix(m.GetInputType(), ".")] = true
			used[strings.TrimPrefix(m.GetOutputType(), ".")] = true
		}
	}
	declares := func(dep *descriptorpb.FileDescriptorProto, seen map[string]bool) bool {
		var names []string
		var collect func(prefix string, ms []*descriptorpb.DescriptorProto, es []*descriptorpb.EnumDescriptorProto)
		collect = func(prefix string, ms []*descriptorpb.DescriptorProto, es []*descriptorpb.EnumDescriptorProto) {
			for _, m := range ms {
				n := prefix + m.GetName()
				names = append(names, n)
				collect(n+".", m.GetNestedType(), m.GetEnumType())
			}
			for _, e := range es {
				names = append(names, prefix+e.GetName())
			}
		}
		pfx := ""
		if dep.GetPackage() != "" {
			pfx = dep.GetPackage() + "."
		}
		collect(pfx, dep.GetMessageType(), dep.GetEnumType())
		for _, n := range names {
			if used[n] {
				return true
			}
		}
		return false
	}
	public := map[int32]bool{}
	for _, i := range f.GetPublicDependency() {
		public[i] = true
	}
	var deps []string
	var pub []int32
	for i, d := range f.GetDependency() {
		dep := byPath[d]
		keep := public[int32(i)] || (dep != nil && (declares(dep, nil) || publicDeclares(dep, byPath, declares)))
		if !keep {
			continue
		}
		if public[int32(i)] {
			pub = append(pub, int32(len(deps)))
		}
		deps = append(deps, d)
	}
	f.Dependency, f.PublicDependency, f.WeakDependency = deps, pub, nil
	// Source locations of imports point at the old indexes; drop them.
	if sci := f.GetSourceCodeInfo(); sci != nil {
		var locs []*descriptorpb.SourceCodeInfo_Location
		for _, l := range sci.GetLocation() {
			if p := l.GetPath(); len(p) > 0 && (p[0] == 3 || p[0] == 10 || p[0] == 11) {
				continue
			}
			locs = append(locs, l)
		}
		sci.Location = locs
	}
}

// publicDeclares reports whether a file publicly re-exports one declaring a
// used type.
func publicDeclares(dep *descriptorpb.FileDescriptorProto, byPath map[string]*descriptorpb.FileDescriptorProto, declares func(*descriptorpb.FileDescriptorProto, map[string]bool) bool) bool {
	for _, i := range dep.GetPublicDependency() {
		if int(i) < len(dep.GetDependency()) {
			if d := byPath[dep.GetDependency()[i]]; d != nil && declares(d, nil) {
				return true
			}
		}
	}
	return false
}
