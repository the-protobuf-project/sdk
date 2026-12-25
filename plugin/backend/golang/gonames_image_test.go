// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"

	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/sdk/internal/testproto"
)

// imageOf builds a reference image (a descriptor set with its imports) for
// each module under dir/refs and returns their paths, colon-separated, as the
// references= parameter takes them; "" for a case without refs/.
func imageOf(t *testing.T, dir string) string {
	t.Helper()
	mods, err := os.ReadDir(filepath.Join(dir, "refs"))
	if err != nil {
		return ""
	}
	var images []string
	for _, m := range mods {
		md := filepath.Join(dir, "refs", m.Name())
		var files []string
		_ = filepath.WalkDir(md, func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(p, ".proto") {
				rel, _ := filepath.Rel(md, p)
				files = append(files, filepath.ToSlash(rel))
			}
			return nil
		})
		req := compile(t, md, "", files, "")
		b, err := proto.Marshal(&descriptorpb.FileDescriptorSet{File: req.GetProtoFile()})
		if err != nil {
			t.Fatal(err)
		}
		img := filepath.Join(t.TempDir(), m.Name()+".binpb")
		if err := os.WriteFile(img, b, 0o644); err != nil {
			t.Fatal(err)
		}
		images = append(images, img)
	}
	return strings.Join(images, ":")
}

// compile builds a case's request in process. Imports that are not in the
// case (googleapis, service/v1) come from $BASELINE_PREFIX/include; a file
// protocompile cannot read (edition 2024's import option) goes through protoc.
func compile(t *testing.T, protoDir, imports string, module []string, param string) *pluginpb.CodeGeneratorRequest {
	t.Helper()
	inc := []string{imports}
	if p := os.Getenv("BASELINE_PREFIX"); p != "" {
		inc = append(inc, filepath.Join(p, "include"))
	}
	req, err := testproto.Request(protoDir, inc, module, param)
	if err == nil {
		return req
	}
	if os.Getenv("BASELINE_PREFIX") == "" {
		t.Skipf("needs BASELINE_PREFIX (include/): %v", err)
	}
	out := filepath.Join(t.TempDir(), "set.binpb")
	args := []string{"-I", protoDir, "-I", imports, "-I", inc[1], "--include_imports", "--descriptor_set_out=" + out}
	if b, err := exec.Command("protoc", append(args, module...)...).CombinedOutput(); err != nil {
		t.Skipf("protocompile: %v; protoc: %v\n%s", err, err, b)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	set := &descriptorpb.FileDescriptorSet{}
	if err := proto.Unmarshal(b, set); err != nil {
		t.Fatal(err)
	}
	return &pluginpb.CodeGeneratorRequest{FileToGenerate: module, Parameter: proto.String(param), ProtoFile: set.File}
}
