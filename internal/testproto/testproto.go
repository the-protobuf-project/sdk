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
// their imports, to out: a reference image, as references= takes it.
func Image(t testing.TB, out, dir string, importDirs ...string) {
	t.Helper()
	kiln, args := kilnArgs(t, "--emit=descriptors="+out, dir, importDirs)
	if b, err := exec.Command(kiln, args...).CombinedOutput(); err != nil {
		t.Fatalf("%s could not compile %s (%v):\n%s", kiln, dir, err, b)
	}
}

// Refused is Request for protos that kiln may refuse: it returns what kiln
// says (and no request) when it cannot build the request with its Context,
// as it does for a graph it refuses; the plugin under protoc would then run
// kiln on the request's files and pass that on.
func Refused(t testing.TB, dir string, importDirs []string, parameter string) (*pluginpb.CodeGeneratorRequest, string) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "request.binpb")
	kiln, args := kilnArgs(t, "--emit=plugin-request="+out, dir, importDirs)
	if b, err := exec.Command(kiln, args...).CombinedOutput(); err != nil {
		return nil, string(b)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	req := &pluginpb.CodeGeneratorRequest{}
	if err := proto.Unmarshal(b, req); err != nil {
		t.Fatal(err)
	}
	req.Parameter = proto.String(parameter)
	return req, ""
}

func kilnArgs(t testing.TB, emit, dir string, importDirs []string) (string, []string) {
	kiln, err := plugin.FindKiln()
	if err != nil {
		t.Fatal(err)
	}
	args := []string{emit, "-I", dir}
	for _, d := range importDirs {
		if fi, err := os.Stat(d); err == nil && fi.IsDir() {
			args = append(args, "-I", d)
		}
	}
	return kiln, append(args, dir)
}
