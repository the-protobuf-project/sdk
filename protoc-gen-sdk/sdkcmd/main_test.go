// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package sdkcmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// The two main packages, built once with a version stamped in.
var bins struct{ sdk, old string }

const stamped = "9.8.7"

// TestMain builds protoc-gen-sdk/ and plugin/cmd/protoc-gen-sdk/ with
// -X plugin/version.Version, as the release does, so the tests can run them.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "sdkcmd-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code := 1
	defer func() {
		if err := os.RemoveAll(dir); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(code)
	}()
	flags := "-X github.com/the-protobuf-project/sdk/plugin/version.Version=" + stamped
	bins.sdk, bins.old = filepath.Join(dir, "protoc-gen-sdk"), filepath.Join(dir, "old-protoc-gen-sdk")
	for pkg, out := range map[string]string{"..": bins.sdk, "../../plugin/cmd/protoc-gen-sdk": bins.old} {
		if b, err := exec.Command("go", "build", "-ldflags", flags, "-o", out, pkg).CombinedOutput(); err != nil {
			fmt.Fprintf(os.Stderr, "go build %s: %v\n%s", pkg, err, b)
			return
		}
	}
	registerBackends()
	code = m.Run()
}

// root is the repository root, where examples/ and testdata/ are.
func root() string { return filepath.Join("..", "..") }
