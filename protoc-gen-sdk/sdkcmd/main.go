// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package sdkcmd is the program protoc-gen-sdk, as a package: what both of its
// main packages run, so `go install` works at
// github.com/the-protobuf-project/sdk/protoc-gen-sdk and at the old path
// .../plugin/cmd/protoc-gen-sdk. A main package cannot be imported; each is a
// shim that calls [Main].
//
// It is not an API: it exists for those two shims, and may change with any
// release.
//
// The plugin is a kiln plugin, an ordinary protoc plugin, so kiln, protoc and
// buf all run it:
//
//	kiln --emit=sdk=gen -C sdk.lang=go -C sdk.config=sdk.yaml
//	protoc --sdk_out=gen --sdk_opt=lang=go,config=sdk.yaml api.proto
//
// It generates a complete SDK repository per language (see package generator).
// Under kiln the API graph and the facts come with the request. Under protoc
// and buf the plugin runs kiln to get them, so kiln must be installed.
package sdkcmd

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/sdk/plugin/backend/golang"
	"github.com/the-protobuf-project/sdk/plugin/backend/python"
	"github.com/the-protobuf-project/sdk/plugin/backend/rust"
	"github.com/the-protobuf-project/sdk/plugin/backend/typescript"
	"github.com/the-protobuf-project/sdk/plugin/config"
	"github.com/the-protobuf-project/sdk/plugin/generator"
	"github.com/the-protobuf-project/sdk/plugin/version"
)

// options are the editions the plugin supports. abi/go sets a range for
// every plugin; serve takes it out of the response again (see serve).
var options = plugin.Options{}

// Main runs the plugin: it answers the protoc stand-in librarian calls,
// -version, --version and --gapic-version, and otherwise serves the request
// kiln, protoc or buf sends on stdin.
func Main() {
	// Run as protoc by the Rust backend's librarian: answer from the
	// descriptors buf compiled (plugin/backend/rust/protoc.go).
	if rust.IsProtoc(os.Args[0]) {
		if err := rust.RunProtoc(os.Args[1:]); err != nil {
			fail(err)
		}
		return
	}
	v := version.Resolve()
	if len(os.Args) == 2 && (os.Args[1] == "-version" || os.Args[1] == "--version") {
		fmt.Printf("protoc-gen-sdk %s\n", v)
		return
	}
	// --gapic-version <language> [sdk.yaml]: the GAPIC version that
	// language generates with (the GitHub Action installs it). The config
	// defaults to api/sdk.yaml, where generated repositories keep it.
	if len(os.Args) >= 3 && len(os.Args) <= 4 && os.Args[1] == "--gapic-version" {
		path := "api/sdk.yaml"
		if len(os.Args) == 4 {
			path = os.Args[3]
		}
		c, err := config.Load(path)
		if err != nil {
			fail(err)
		}
		gv, err := c.GAPICVersion(os.Args[2])
		if err != nil {
			fail(err)
		}
		fmt.Println(gv)
		return
	}
	registerBackends()
	if err := serve(os.Stdin, os.Stdout, v); err != nil {
		fail(err)
	}
}

// registerBackends makes the languages lang= names available.
func registerBackends() {
	generator.Register(golang.Backend{})
	generator.Register(python.Backend{})
	generator.Register(typescript.Backend{})
	generator.Register(rust.Backend{})
}

// serve reads a request from in, runs the generator on it and writes the
// response to out.
//
// TEMPORARY: abi/go's Options.Serve always says the plugin supports editions
// and from which to which (kiln gap: Options cannot say "not at all"). This
// plugin still refuses editions files (protoc then writes "is an editions
// file, but code generator protoc-gen-sdk hasn't been updated"), so the
// response is rewritten to what it was before: PROTO3_OPTIONAL only. Drop the
// rewrite with the package that adds editions.
func serve(in io.Reader, out io.Writer, v string) error {
	var buf bytes.Buffer
	err := options.Serve(in, &buf, func(g *plugin.Gen) error { return generate(g, v) })
	if err != nil {
		return err
	}
	resp := &pluginpb.CodeGeneratorResponse{}
	if err := proto.Unmarshal(buf.Bytes(), resp); err != nil {
		return err
	}
	resp.SupportedFeatures = proto.Uint64(uint64(pluginpb.CodeGeneratorResponse_FEATURE_PROTO3_OPTIONAL))
	resp.MinimumEdition, resp.MaximumEdition = nil, nil
	data, err := proto.Marshal(resp)
	if err != nil {
		return err
	}
	_, err = out.Write(data)
	return err
}

// generate builds the model from the request's descriptors (plugin/ir) and
// writes what the backend lang= names.
func generate(g *plugin.Gen, v string) error {
	// kiln's Context is not read yet (the model still comes from plugin/ir),
	// but the plugin is a kiln plugin: without kiln it says so now, as it
	// will when it reads the Context.
	if _, err := g.Context(); err != nil {
		return err
	}
	files, err := generator.Generate(withoutContext(g.Request), v)
	if err != nil {
		return err
	}
	for _, f := range files {
		g.Write(f.Path, f.Content)
	}
	return nil
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "protoc-gen-sdk:", err)
	os.Exit(1)
}
