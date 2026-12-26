// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// treeFile is a file read from a directory tree.
type treeFile struct {
	src     string // relative to the config directory
	rel     string // relative to the tree's root
	content []byte
}

// readTree reads every file under dir/sub.
func readTree(dir, sub string) ([]treeFile, error) {
	root := filepath.Join(dir, sub)
	var out []treeFile
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() == ".DS_Store" {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		src, _ := filepath.Rel(dir, p)
		out = append(out, treeFile{src: filepath.ToSlash(src), rel: filepath.ToSlash(rel), content: b})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("sdk: custom files: %w", err)
	}
	return out, nil
}
