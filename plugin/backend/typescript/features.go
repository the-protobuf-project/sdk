// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

import (
	"fmt"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"
)

// features reads from kiln's graph what a file's syntax line would only
// guess at: the features of a field, resolved for its file's syntax or
// edition (explicit presence, packed or expanded encoding), and whether a
// file is in an edition. The graph of a file is decoded when first asked.
type features struct {
	gen    *plugin.Gen
	files  map[string]*irv1.File
	fields map[string]fieldFeatures
}

// fieldFeatures are the resolved features the TypeScript backend uses.
type fieldFeatures struct {
	// ProtoOptional is set for a proto3 optional field: it is the only
	// member of a synthetic oneof.
	ProtoOptional bool
	// Expanded is set for a repeated field written one element at a time.
	Expanded bool
}

func newFeatures(g *plugin.Gen) *features {
	return &features{gen: g, files: map[string]*irv1.File{}, fields: map[string]fieldFeatures{}}
}

// file returns the graph of the file at path.
func (x *features) file(path string) (*irv1.File, error) {
	if f, ok := x.files[path]; ok {
		return f, nil
	}
	if x.gen == nil {
		return nil, fmt.Errorf("sdk: typescript: internal error: no kiln graph to read %s from", path)
	}
	f, err := x.gen.IRFile(path)
	if err != nil {
		return nil, fmt.Errorf("sdk: typescript: reading %s from kiln's graph: %w", path, err)
	}
	x.files[path] = f
	x.index(f.Messages)
	return f, nil
}

// Edition reports whether the file at path is in an edition (syntax
// "editions" in the graph).
func (x *features) Edition(path string) (bool, error) {
	f, err := x.file(path)
	if err != nil {
		return false, err
	}
	return f.Syntax == "editions", nil
}

// Field returns the resolved features of the field with the full name full,
// declared in the file at path.
func (x *features) Field(path, full string) (fieldFeatures, error) {
	if _, err := x.file(path); err != nil {
		return fieldFeatures{}, err
	}
	ff, ok := x.fields[full]
	if !ok {
		return fieldFeatures{}, fmt.Errorf("sdk: typescript: field %s of %s is not in kiln's graph", full, path)
	}
	return ff, nil
}

func (x *features) index(msgs []irv1.Message) {
	for i := range msgs {
		m := &msgs[i]
		synthetic := map[string]bool{}
		for _, o := range m.Oneofs {
			synthetic[o.Name] = o.Synthetic
		}
		for _, f := range m.Fields {
			x.fields[f.Name] = fieldFeatures{
				ProtoOptional: f.Oneof != "" && synthetic[f.Oneof],
				Expanded:      f.Expanded,
			}
		}
		x.index(m.Messages)
	}
}
