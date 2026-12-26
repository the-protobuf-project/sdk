// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

import (
	"strings"

	"google.golang.org/protobuf/types/descriptorpb"
)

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
