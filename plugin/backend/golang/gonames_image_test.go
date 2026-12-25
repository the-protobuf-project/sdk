// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/sdk/internal/testproto"
)

// imageOf builds a reference image (a descriptor set with its imports, by
// kiln) for each module under dir/refs and returns their paths,
// colon-separated, as the references= parameter takes them; "" for a case
// without refs/.
func imageOf(t *testing.T, dir string) string {
	t.Helper()
	mods, err := os.ReadDir(filepath.Join(dir, "refs"))
	if err != nil {
		return ""
	}
	var images []string
	for _, m := range mods {
		images = append(images, testproto.Image(t, filepath.Join(dir, "refs", m.Name()), importDirs(dir)...))
	}
	return strings.Join(images, ":")
}
