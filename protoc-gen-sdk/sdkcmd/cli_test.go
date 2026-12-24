// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package sdkcmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
)

// output runs the program and returns its stdout and stderr, and its status.
func output(t *testing.T, bin string, env []string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Env = append(os.Environ(), env...)
	var out, errb strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	if ee, ok := err.(*exec.ExitError); ok {
		return out.String(), errb.String(), ee.ExitCode()
	}
	if err != nil {
		t.Fatal(err)
	}
	return out.String(), errb.String(), 0
}

// TestVersionFlag: both main packages print the version the release stamps
// with -X plugin/version.Version, as the old plugin did.
func TestVersionFlag(t *testing.T) {
	for _, bin := range []string{bins.sdk, bins.old} {
		for _, flag := range []string{"-version", "--version"} {
			out, _, code := output(t, bin, nil, flag)
			if want := "protoc-gen-sdk " + stamped + "\n"; out != want || code != 0 {
				t.Errorf("%s %s = %q (status %d), want %q", filepath.Base(bin), flag, out, code, want)
			}
		}
	}
}

// TestGapicVersion: --gapic-version LANG [sdk.yaml] prints the GAPIC version
// the language generates with, or says why it cannot, as before.
func TestGapicVersion(t *testing.T) {
	cfg := func(lang string) string { return filepath.Join(root(), "testdata", lang, "acme", "sdk.yaml") }
	tests := []struct {
		args []string
		out  string
		err  string
	}{
		{[]string{"go", filepath.Join(root(), "examples", "acme", "sdk.yaml")}, "0.65.0\n", ""},
		{[]string{"python", cfg("python")}, "1.43.1\n", ""},
		{[]string{"typescript", cfg("typescript")}, "5.3.0\n", ""},
		{[]string{"rust", cfg("rust")}, "0.53.0\n", ""},
		{[]string{"python", filepath.Join(root(), "examples", "acme", "sdk.yaml")}, "", "protoc-gen-sdk: sdk: languages.python is not configured\n"},
		{[]string{"go", "/nonexistent.yaml"}, "", "protoc-gen-sdk: sdk: read config: open /nonexistent.yaml: no such file or directory\n"},
		{[]string{"cobol", cfg("python")}, "", "protoc-gen-sdk: sdk: languages.cobol is not configured\n"},
	}
	for _, tt := range tests {
		for _, bin := range []string{bins.sdk, bins.old} {
			out, errs, code := output(t, bin, nil, append([]string{"--gapic-version"}, tt.args...)...)
			if out != tt.out || errs != tt.err || (code != 0) != (tt.err != "") {
				t.Errorf("%s --gapic-version %v = %q, %q (status %d), want %q, %q", filepath.Base(bin), tt.args, out, errs, code, tt.out, tt.err)
			}
		}
	}
}

// TestProtocStandIn: started as protoc with PROTOC_GEN_SDK_DESCRIPTORS set,
// as the Rust backend starts it for librarian, the program answers from the
// descriptors and never serves a request.
func TestProtocStandIn(t *testing.T) {
	dir := t.TempDir()
	protoc := filepath.Join(dir, "protoc")
	if err := os.Symlink(bins.sdk, protoc); err != nil {
		t.Skip("no symlinks:", err)
	}
	set, err := proto.Marshal(&descriptorpb.FileDescriptorSet{File: []*descriptorpb.FileDescriptorProto{
		{Name: proto.String("a/a.proto"), Dependency: []string{"b/b.proto"}},
		{Name: proto.String("b/b.proto")},
		{Name: proto.String("c/c.proto")},
	}})
	if err != nil {
		t.Fatal(err)
	}
	descs := filepath.Join(dir, "all.binpb")
	if err := os.WriteFile(descs, set, 0o644); err != nil {
		t.Fatal(err)
	}
	env := []string{"PROTOC_GEN_SDK_DESCRIPTORS=" + descs}

	if out, _, code := output(t, protoc, env, "--version"); out != "libprotoc 33.2\n" || code != 0 {
		t.Errorf("protoc --version = %q (status %d), want libprotoc 33.2", out, code)
	}
	got := filepath.Join(dir, "out.binpb")
	if _, errs, code := output(t, protoc, env, "--descriptor_set_out="+got, "--include_imports", "-I", dir, filepath.Join(dir, "a/a.proto")); code != 0 {
		t.Fatalf("protoc --descriptor_set_out: status %d: %s", code, errs)
	}
	b, err := os.ReadFile(got)
	if err != nil {
		t.Fatal(err)
	}
	var out descriptorpb.FileDescriptorSet
	if err := proto.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range out.File {
		names = append(names, f.GetName())
	}
	if strings.Join(names, " ") != "b/b.proto a/a.proto" {
		t.Errorf("the set holds %v, want b/b.proto a/a.proto (the file and its imports, imports first)", names)
	}
	if _, errs, code := output(t, protoc, env, "a.proto"); code != 1 || !strings.HasPrefix(errs, "protoc-gen-sdk: protoc: protoc-gen-sdk only answers") {
		t.Errorf("protoc a.proto = status %d, %q, want the refusal of everything but --descriptor_set_out", code, errs)
	}
}
