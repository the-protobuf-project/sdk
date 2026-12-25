// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/sdk/plugin/version"
)

// checkKiln refuses a kiln older than version.MinKilnVersion. abi/go compares
// only the IR and facts format versions, which did not change while members
// this plugin reads (HttpRule.variables, aip.pagination, aip.parents) were
// added, so an older kiln would give empty members and a different output.
// An error of Context is not this check's to report: the code that reads the
// graph reports it, with the same text as before.
func checkKiln(g *plugin.Gen) error {
	c, err := g.Context()
	if err != nil {
		return nil
	}
	return checkKilnVersion(c.GetKilnVersion())
}

// checkKilnVersion is checkKiln for the kiln_version the Context names.
func checkKilnVersion(got string) error {
	if !kilnOlder(got, version.MinKilnVersion) {
		return nil
	}
	return fmt.Errorf("sdk: kiln %s is older than %s, which this plugin needs: install kiln %s (\"brew install --cask the-protobuf-project/tap/kiln@%s\", or see https://github.com/the-protobuf-project/kiln), or set KILN to its path",
		strings.TrimPrefix(got, "v"), version.MinKilnVersion, version.KilnVersion, version.KilnVersion)
}

// kilnOlder reports whether got is an older release than want, as semantic
// versions with an optional leading "v". An empty or unparsable got (a
// development build, or the requests of kiln plugin test) is not older. A
// pre-release is older than its release, so 0.4.3-rc1 is older than 0.4.3,
// and 0.4.4-0.20261225 is newer than 0.4.3.
func kilnOlder(got, want string) bool {
	g, gpre, ok := parseSemver(got)
	if !ok {
		return false
	}
	w, _, ok := parseSemver(want)
	if !ok {
		return false
	}
	for i := range g {
		if g[i] != w[i] {
			return g[i] < w[i]
		}
	}
	return gpre
}

// parseSemver returns the three numbers of v, and whether it has a
// pre-release part.
func parseSemver(v string) (n [3]int, pre, ok bool) {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	v, _, _ = strings.Cut(v, "+")
	v, p, hasPre := strings.Cut(v, "-")
	if hasPre && p == "" {
		return n, false, false
	}
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return n, false, false
	}
	for i, s := range parts {
		x, err := strconv.Atoi(s)
		if err != nil || x < 0 || s != strconv.Itoa(x) {
			return n, false, false
		}
		n[i] = x
	}
	return n, hasPre, true
}
