// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package version

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// TestKilnPinsAgree holds every place that names a kiln release to
// KilnVersion: bump the constant and all of them together.
func TestKilnPinsAgree(t *testing.T) {
	root := filepath.Join("..", "..")
	checks := []struct{ file, re, want string }{
		{"go.mod", `github\.com/the-protobuf-project/kiln/abi/go v(\S+)`, KilnVersion},
		{".github/actions/setup-kiln/action.yaml", `KILN_VERSION: v(\S+)`, KilnVersion},
		{"action.yaml", `KILN_VERSION: v(\S+)`, KilnVersion},
		{".github/release/goreleaser.yaml", `cask: the-protobuf-project/tap/kiln@(\S+)`, KilnVersion},
	}
	for _, c := range checks {
		b, err := os.ReadFile(filepath.Join(root, c.file))
		if err != nil {
			t.Errorf("%s: %v", c.file, err)
			continue
		}
		m := regexp.MustCompile(c.re).FindSubmatch(b)
		if m == nil {
			t.Errorf("%s: no kiln version matching %s; want %s (plugin/version.KilnVersion)", c.file, c.re, c.want)
		} else if got := string(m[1]); got != c.want {
			t.Errorf("%s pins kiln %s, but plugin/version.KilnVersion is %s", c.file, got, c.want)
		}
	}
}
