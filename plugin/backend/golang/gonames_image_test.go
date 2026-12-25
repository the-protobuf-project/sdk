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
		img := filepath.Join(t.TempDir(), m.Name()+".binpb")
		testproto.Image(t, img, filepath.Join(dir, "refs", m.Name()), importDirs(dir)...)
		images = append(images, img)
	}
	return strings.Join(images, ":")
}
