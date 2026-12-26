// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package version

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// platforms maps the platform names of MODULE.bazel's KILN_SHA256 to the
// SHA_* variables of the install steps.
var platforms = map[string]string{
	"linux-amd64":  "SHA_LINUX_AMD64",
	"linux-arm64":  "SHA_LINUX_ARM64",
	"darwin-amd64": "SHA_DARWIN_AMD64",
	"darwin-arm64": "SHA_DARWIN_ARM64",
}

func read(t *testing.T, file string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", file))
	if err != nil {
		t.Errorf("%s: %v", file, err)
	}
	return string(b)
}

// TestKilnPinsAgree holds every place that names a kiln release to
// KilnVersion: bump the constant and all of them together.
func TestKilnPinsAgree(t *testing.T) {
	checks := []struct{ file, re, want string }{
		{"go.mod", `github\.com/the-protobuf-project/kiln/abi/go v(\S+)`, KilnVersion},
		{".github/actions/setup-kiln/action.yaml", `KILN_VERSION: v(\S+)`, KilnVersion},
		{"action.yaml", `KILN_VERSION: v(\S+)`, KilnVersion},
		{".github/release/goreleaser.yaml", `cask: the-protobuf-project/tap/kiln@(\S+)`, KilnVersion},
		{"MODULE.bazel", `bazel_dep\(name = "tpp_kiln\.abi", version = "([^"]+)"`, KilnVersion},
		{"MODULE.bazel", `KILN_VERSION = "([^"]+)"`, KilnVersion},
	}
	for _, c := range checks {
		m := regexp.MustCompile(c.re).FindStringSubmatch(read(t, c.file))
		if m == nil {
			t.Errorf("%s: no kiln version matching %s; want %s (plugin/version.KilnVersion)", c.file, c.re, c.want)
		} else if m[1] != c.want {
			t.Errorf("%s pins kiln %s, but plugin/version.KilnVersion is %s", c.file, m[1], c.want)
		}
	}
}

// TestMinKilnNotNewer: the oldest accepted kiln is not newer than the pin.
func TestMinKilnNotNewer(t *testing.T) {
	parse := func(v string) (n [3]int) {
		parts := strings.Split(v, ".")
		if len(parts) != 3 {
			t.Fatalf("%q is not X.Y.Z", v)
		}
		for i, s := range parts {
			x, err := strconv.Atoi(s)
			if err != nil {
				t.Fatalf("%q is not X.Y.Z: %v", v, err)
			}
			n[i] = x
		}
		return n
	}
	min, pin := parse(MinKilnVersion), parse(KilnVersion)
	for i := range min {
		if min[i] != pin[i] {
			if min[i] > pin[i] {
				t.Errorf("MinKilnVersion %s is newer than KilnVersion %s", MinKilnVersion, KilnVersion)
			}
			return
		}
	}
}

// TestKilnChecksumsAgree holds the four sha256 of the kiln release binaries in
// MODULE.bazel (KILN_SHA256) to the SHA_* values of the install steps.
func TestKilnChecksumsAgree(t *testing.T) {
	module := read(t, "MODULE.bazel")
	for platform, name := range platforms {
		m := regexp.MustCompile(`"` + platform + `": "([0-9a-f]{64})"`).FindStringSubmatch(module)
		if m == nil {
			t.Errorf("MODULE.bazel: no KILN_SHA256 entry for %s", platform)
			continue
		}
		for _, file := range []string{".github/actions/setup-kiln/action.yaml", "action.yaml"} {
			s := regexp.MustCompile(name + `: ([0-9a-f]{64})\b`).FindStringSubmatch(read(t, file))
			if s == nil {
				t.Errorf("%s: no %s", file, name)
			} else if s[1] != m[1] {
				t.Errorf("%s: %s is %s, but MODULE.bazel KILN_SHA256[%q] is %s", file, name, s[1], platform, m[1])
			}
		}
	}
}
