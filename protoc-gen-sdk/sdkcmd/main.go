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

// options say the plugin supports no edition: it refuses editions files, and
// protoc then writes "is an editions file, but code generator protoc-gen-sdk
// hasn't been updated to support editions yet". The response declares only
// FEATURE_PROTO3_OPTIONAL. Drop NoEditions with the package that adds
// editions.
var options = plugin.Options{NoEditions: true}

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
func serve(in io.Reader, out io.Writer, v string) error {
	return options.Serve(in, out, func(g *plugin.Gen) error { return generate(g, v) })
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
	// What the plugin forwards to a GAPIC program or to librarian is the
	// request protoc sends, byte for byte, whoever runs the plugin.
	b, err := plugin.StripContext(g.Request)
	if err != nil {
		return err
	}
	req := &pluginpb.CodeGeneratorRequest{}
	if err := proto.Unmarshal(b, req); err != nil {
		return err
	}
	files, err := generator.Generate(req, v)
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
