// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// protoc-gen-sdk generates a complete SDK repository per language — client,
// typed errors, pagination, README, docs, examples, tests and CI — from a
// protobuf/AIP API and sdk.yaml, on top of Google's GAPIC generators.
//
//	plugins:
//	  - local: protoc-gen-sdk
//	    out: acme-go
//	    strategy: all
//	    opt: [lang=go, config=sdk.yaml]
package main

import (
	"fmt"
	"io"
	"os"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/sdk/plugin/backend/golang"
	"github.com/the-protobuf-project/sdk/plugin/backend/python"
	"github.com/the-protobuf-project/sdk/plugin/backend/rust"
	"github.com/the-protobuf-project/sdk/plugin/backend/typescript"
	"github.com/the-protobuf-project/sdk/plugin/config"
	"github.com/the-protobuf-project/sdk/plugin/generator"
	"github.com/the-protobuf-project/sdk/plugin/version"
)

func main() {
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
	generator.Register(golang.Backend{})
	generator.Register(python.Backend{})
	generator.Register(typescript.Backend{})
	generator.Register(rust.Backend{})
	in, err := io.ReadAll(os.Stdin)
	if err != nil {
		fail(err)
	}
	req := &pluginpb.CodeGeneratorRequest{}
	if err := proto.Unmarshal(in, req); err != nil {
		fail(err)
	}
	out, err := proto.Marshal(generator.Run(req, v))
	if err != nil {
		fail(err)
	}
	if _, err := os.Stdout.Write(out); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "protoc-gen-sdk:", err)
	os.Exit(1)
}
