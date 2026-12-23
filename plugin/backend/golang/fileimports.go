// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

import (
	"fmt"
)

// fileImports collects one file's imports.
type fileImports struct {
	self  string // the file's own import path
	paths map[string]bool
	g     *gen
}

func (fi *fileImports) add(path string) {
	if path != "" && path != fi.self {
		fi.paths[path] = true
	}
}

// typ is the Go expression for the protobuf type full in this file:
// "Hold", "acme.Book" or "emptypb.Empty".
func (fi *fileImports) typ(full string) (string, error) {
	id, ok := fi.g.types.goName[full]
	if !ok {
		return "", fmt.Errorf("no Go type for %s", full)
	}
	if string(id.GoImportPath) == fi.self {
		return id.GoName, nil
	}
	fi.add(string(id.GoImportPath))
	return declaredName(string(id.GoImportPath), fi.g.types.pkgName) + "." + id.GoName, nil
}
