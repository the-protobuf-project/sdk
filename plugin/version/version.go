// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package version is protoc-gen-sdk's version, as stamped into generated
// files.
package version

import (
	"regexp"
	"runtime/debug"
	"strings"
)

// KilnVersion is the kiln release protoc-gen-sdk is built against and tested
// with (no leading v). The sdk pins one kiln: abi/go in go.mod, the setup-kiln
// action, action.yaml and the kiln cask in the goreleaser config must all
// match it (TestKilnPinsAgree).
const KilnVersion = "0.4.4"

// MinKilnVersion is the oldest kiln that fills in every member this plugin
// reads, HttpRule.variables and the facts aip.pagination and aip.parents;
// raise it when the plugin starts reading a newer member. A kiln from this
// release up to any newer one is accepted, KilnVersion being the one the
// plugin is tested with.
const MinKilnVersion = "0.4.3"

// Version is set at release: -ldflags "-X github.com/the-protobuf-project/sdk/plugin/version.Version=1.2.3".
var Version = ""

// pseudoVersion matches the timestamp-and-hash part of a Go pseudo-version.
var pseudoVersion = regexp.MustCompile(`\d{14}-[0-9a-f]{12}`)

// Resolve is the release version from ldflags, else a tagged module version
// (go install ...@vX.Y.Z), else "dev". A VCS pseudo-version is never used:
// it changes with every commit, so identical builds would stamp different
// output.
func Resolve() string {
	if Version != "" {
		return strings.TrimPrefix(Version, "v")
	}
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return "dev"
	}
	if v := bi.Main.Version; v != "" && v != "(devel)" && !pseudoVersion.MatchString(v) && !strings.Contains(v, "+dirty") {
		return strings.TrimPrefix(v, "v")
	}
	return "dev"
}
