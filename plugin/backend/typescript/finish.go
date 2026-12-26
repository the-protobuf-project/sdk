// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

import (
	"github.com/the-protobuf-project/sdk/plugin/backend"
)

// finish adds the custom files and converts the result.
func (g *gen) finish(files []genFile) ([]backend.File, error) {
	custom, err := g.customFiles()
	if err != nil {
		return nil, err
	}
	byPath := map[string]int{}
	for i, f := range files {
		byPath[f.path] = i
	}
	for _, c := range custom {
		if i, ok := byPath[c.path]; ok {
			files[i] = c
			continue
		}
		files = append(files, c)
	}
	out := make([]backend.File, 0, len(files))
	for _, f := range files {
		out = append(out, backend.File{Path: f.path, Content: f.content})
	}
	return out, nil
}

// customFiles copies languages.typescript.custom_files verbatim, also under
// api/ so the repository can regenerate itself.
func (g *gen) customFiles() ([]genFile, error) {
	if g.tsCfg.CustomFiles == "" {
		return nil, nil
	}
	files, err := readTree(g.cfg.Dir, g.tsCfg.CustomFiles)
	if err != nil {
		return nil, err
	}
	var out []genFile
	for _, f := range files {
		out = append(out, genFile{path: f.rel, content: f.content})
		out = append(out, genFile{path: "api/" + f.src, content: f.content})
	}
	return out, nil
}
