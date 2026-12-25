// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package ir

// types.go finds the types that are part of the API: kiln's messages and
// enums of the files that declare the selected services' request and
// response messages, and of every file a type in one of them references.

import (
	"sort"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
)

// isGoogle reports whether a package is a google.* one, whose types
// languages take from their own libraries.
func isGoogle(pkg string) bool {
	return strings.HasPrefix(pkg, "google.") || pkg == "google"
}

// collectTypes finds the files whose types are part of the API: those
// declaring the selected services' request and response messages, and every
// file a type in one of them references, transitively. A file is taken
// whole, as protoc-gen-go and its peers generate whole files.
func (b *builder) collectTypes() error {
	k, err := b.kiln()
	if err != nil {
		return err
	}
	b.typeFiles = map[string]bool{}
	var queue []*irv1.File
	enqueue := func(path string) {
		f := k.files[path]
		if f == nil || isGoogle(f.Package) || b.typeFiles[path] {
			return
		}
		b.typeFiles[path] = true
		queue = append(queue, f)
	}
	for _, sd := range b.services {
		for _, m := range k.services[string(sd.FullName())].Methods {
			enqueue(k.fileOf[m.Input])
			enqueue(k.fileOf[m.Output])
		}
	}
	for len(queue) > 0 {
		f := queue[0]
		queue = queue[1:]
		walkGraph(f.Messages, func(m *irv1.Message) {
			for _, fd := range m.Fields {
				if fd.Type == "message" || fd.Type == "enum" {
					enqueue(k.fileOf[fd.TypeName])
				}
			}
		})
	}
	for _, p := range b.order {
		if !b.typeFiles[p] {
			continue
		}
		f := k.files[p]
		af := &File{Path: p, Package: f.Package}
		for _, imp := range f.Imports {
			if b.typeFiles[imp.Path] {
				af.Dependencies = append(af.Dependencies, imp.Path)
			}
		}
		b.api.Files = append(b.api.Files, af)
		walkGraph(f.Messages, func(m *irv1.Message) { b.addMessage(f, m) })
		walkEnums(f, func(e *irv1.Enum) { b.api.Enums = append(b.api.Enums, enum(f, e)) })
	}
	sort.Slice(b.api.Messages, func(i, j int) bool { return b.api.Messages[i].FullName < b.api.Messages[j].FullName })
	sort.Slice(b.api.Enums, func(i, j int) bool { return b.api.Enums[i].FullName < b.api.Enums[j].FullName })
	return nil
}

// walkEnums calls fn for the enums of a file: its own, then those of each
// message, nested ones after the message that holds them.
func walkEnums(f *irv1.File, fn func(*irv1.Enum)) {
	for i := range f.Enums {
		fn(&f.Enums[i])
	}
	walkGraph(f.Messages, func(m *irv1.Message) {
		for i := range m.Enums {
			fn(&m.Enums[i])
		}
	})
}

// nesting is a type's names from its top-level ancestor down: Hold.Window
// gives [Hold Window].
func nesting(pkg, full string) []string {
	if pkg != "" {
		full = strings.TrimPrefix(full, pkg+".")
	}
	return strings.Split(full, ".")
}
