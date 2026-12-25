// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

// gonames_test.go: kiln's gonames gives every Go name protogen gives, on
// every case of the repository, with the request rewritten as prepareTypes
// rewrites it. A name that differs is reported, never special-cased.

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/gonames"
	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/sdk/internal/testproto"
	"github.com/the-protobuf-project/sdk/plugin/backend"
	"github.com/the-protobuf-project/sdk/plugin/generator"
)

const root = "../../.."

var namesCases = []string{
	"testdata/cases/acme", "testdata/cases/acme-grpc", "testdata/cases/acme-streaming",
	"testdata/cases/acme-types", "testdata/python/acme", "testdata/typescript/acme",
	"testdata/rust/acme", "testdata/gapic/resource-definition",
	"protoc-gen-sdk/testdata/_cases/lro", "protoc-gen-sdk/testdata/_cases/pagination-nonaip",
	"protoc-gen-sdk/testdata/_cases/nest-exclude", "protoc-gen-sdk/testdata/_cases/patterns-parents",
	"protoc-gen-sdk/testdata/_cases/methods-batch", "protoc-gen-sdk/testdata/_cases/methods-standard",
	"protoc-gen-sdk/testdata/_cases/proto2", "protoc-gen-sdk/testdata/_cases/refs-two-modules",
	"protoc-gen-sdk/testdata/_cases/errors", "protoc-gen-sdk/testdata/_cases/imported-docs",
	"protoc-gen-sdk/testdata/_cases/methods-custom", "protoc-gen-sdk/testdata/_cases/name-collisions",
	"protoc-gen-sdk/testdata/_cases/edition-2023", "protoc-gen-sdk/testdata/_cases/edition-2024",
}

// capture is the Go backend that stops after prepareTypes and hands the
// rewritten request's protogen view to check.
type capture struct {
	Backend
	check func(*protogen.Plugin)
}

func (c capture) Generate(in *backend.Input) ([]backend.File, error) {
	ts, err := prepareTypes(in.API, in.Request, in.Config.Languages.Go.Module)
	if err != nil {
		return nil, err
	}
	c.check(ts.plugin)
	return nil, nil
}

// caseRequest builds the request of a case as the golden tests do. A case
// without imports/ takes the service.v1 stand-in of testdata/cases/acme.
func caseRequest(t *testing.T, dir string) *pluginpb.CodeGeneratorRequest {
	t.Helper()
	src := dir
	if b, err := os.ReadFile(filepath.Join(dir, "source")); err == nil {
		src = filepath.Join(root, strings.TrimSpace(string(b)))
	}
	cfg := filepath.Join(src, "sdk.yaml")
	if _, err := os.Stat(filepath.Join(dir, "sdk.yaml")); err == nil {
		cfg = filepath.Join(dir, "sdk.yaml")
	}
	param := "lang=go,gapic=off,config=" + cfg
	if refs := imageOf(t, src); refs != "" {
		param += ",references=" + refs
	}
	return testproto.Request(t, filepath.Join(src, "proto"), importDirs(dir, src), param)
}

// importDirs are the protos a case can import without generating them.
func importDirs(dirs ...string) []string {
	out := []string{filepath.Join(root, "testdata", "cases", "acme", "imports")}
	for _, d := range dirs {
		out = append(out, filepath.Join(d, "imports"))
	}
	return out
}

func TestGonamesEqualsProtogen(t *testing.T) {
	for _, c := range namesCases {
		t.Run(c, func(t *testing.T) {
			dir := filepath.Join(root, c)
			req := caseRequest(t, dir)
			var diffs []string
			generator.Backends["go"] = capture{check: func(p *protogen.Plugin) {
				diffs = compareNames(t, p)
			}}
			defer generator.Register(Backend{})
			if _, err := generator.Generate(req, "test"); err != nil {
				t.Fatal(err)
			}
			if len(diffs) > 0 {
				sort.Strings(diffs)
				t.Errorf("%d names differ:\n%s", len(diffs), strings.Join(diffs, "\n"))
			}
		})
	}
}

func compareNames(t *testing.T, p *protogen.Plugin) []string {
	t.Helper()
	req := proto.Clone(p.Request).(*pluginpb.CodeGeneratorRequest)
	n, err := gonames.New(req)
	if err != nil {
		t.Fatalf("gonames.New: %v", err)
	}
	var diffs []string
	eq := func(what, want, got string) {
		if want != got {
			diffs = append(diffs, fmt.Sprintf("%s: protogen %q, gonames %q", what, want, got))
		}
	}
	id := func(i protogen.GoIdent) string { return string(i.GoImportPath) + "." + i.GoName }
	gid := func(i gonames.Ident) string { return i.ImportPath + "." + i.Name }
	var enum func(e *protogen.Enum)
	enum = func(e *protogen.Enum) {
		eq("enum "+string(e.Desc.FullName()), id(e.GoIdent), gid(n.Enum(e.Desc)))
		for _, v := range e.Values {
			eq("enum value "+string(v.Desc.FullName()), id(v.GoIdent), gid(n.EnumValue(v.Desc)))
		}
	}
	var field func(f *protogen.Field)
	field = func(f *protogen.Field) {
		w := "field " + string(f.Desc.FullName())
		eq(w, f.GoName, n.Field(f.Desc))
		eq(w+" getter", "Get"+f.GoName, "Get"+n.Field(f.Desc))
		if f.Oneof != nil && !f.Desc.HasOptionalKeyword() {
			eq(w+" wrapper", id(f.GoIdent), gid(n.OneofWrapper(f.Desc)))
		}
	}
	var msg func(m *protogen.Message)
	msg = func(m *protogen.Message) {
		eq("message "+string(m.Desc.FullName()), id(m.GoIdent), gid(n.Message(m.Desc)))
		for _, f := range m.Fields {
			field(f)
		}
		for _, o := range m.Oneofs {
			if o.Desc.IsSynthetic() {
				continue
			}
			w := "oneof " + string(o.Desc.FullName())
			eq(w, o.GoName, n.Oneof(o.Desc))
			// protogen's GoIdent is the exported name; protoc-gen-go writes the
			// interface as "is" and that name.
			eq(w+" interface", string(o.GoIdent.GoImportPath)+".is"+o.GoIdent.GoName, gid(n.OneofInterface(o.Desc)))
		}
		for _, e := range m.Enums {
			enum(e)
		}
		for _, x := range m.Messages {
			msg(x)
		}
	}
	for _, f := range p.Files {
		gf, ok := n.File(f.Desc.Path())
		if !ok {
			diffs = append(diffs, "file "+f.Desc.Path()+": unknown to gonames")
			continue
		}
		eq("file "+f.Desc.Path()+" import path", string(f.GoImportPath), gf.ImportPath)
		eq("file "+f.Desc.Path()+" package", string(f.GoPackageName), gf.PackageName)
		for _, e := range f.Enums {
			enum(e)
		}
		for _, m := range f.Messages {
			msg(m)
		}
	}
	return diffs
}
