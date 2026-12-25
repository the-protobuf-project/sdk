// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package testproto builds the requests and reference images of the tests
// through kiln, as `kiln plugin test` does: kiln compiles the protos (it has
// google/api, google/protobuf and the rest of the well-known imports itself,
// and takes editions 2023 and 2024), and the request carries kiln's Context.
// kiln is found through KILN, then PATH (.github/actions/setup-kiln installs
// the version go.mod pins).
package testproto

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/kiln/abi/go/plugintest"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/pluginpb"
)

// Request is the request kiln makes for the protos in dir: every file there
// is a file to generate; the files of importDirs (the stand-ins of BSR
// dependencies) can be imported and are not generated. A directory that does
// not exist is left out. parameter is the plugin parameter.
func Request(t testing.TB, dir string, importDirs []string, parameter string) *pluginpb.CodeGeneratorRequest {
	t.Helper()
	var imports []string
	for _, d := range importDirs {
		if fi, err := os.Stat(d); err == nil && fi.IsDir() {
			imports = append(imports, d)
		}
	}
	req := &pluginpb.CodeGeneratorRequest{}
	if err := proto.Unmarshal(plugintest.Request(t, dir, parameter, imports...), req); err != nil {
		t.Fatal(err)
	}
	return req
}

// Image writes the descriptor set kiln builds for the protos in dir, with
// their imports, to a file in the test's temporary directory and returns its
// path: a reference image, as references= takes it.
func Image(t testing.TB, dir string, importDirs ...string) string {
	t.Helper()
	kiln, err := plugin.FindKiln()
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), filepath.Base(dir)+".binpb")
	args := []string{"--emit=descriptors=" + out, "-I", dir}
	for _, d := range importDirs {
		if fi, err := os.Stat(d); err == nil && fi.IsDir() {
			args = append(args, "-I", d)
		}
	}
	if b, err := exec.Command(kiln, append(args, dir)...).CombinedOutput(); err != nil {
		t.Fatalf("%s could not compile %s (%v):\n%s", kiln, dir, err, b)
	}
	return out
}
