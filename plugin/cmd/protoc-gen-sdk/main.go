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
	"github.com/the-protobuf-project/sdk/plugin/backend/typescript"
	"github.com/the-protobuf-project/sdk/plugin/generator"
	"github.com/the-protobuf-project/sdk/plugin/version"
)

func main() {
	v := version.Resolve()
	if len(os.Args) == 2 && (os.Args[1] == "-version" || os.Args[1] == "--version") {
		fmt.Printf("protoc-gen-sdk %s\n", v)
		return
	}
	generator.Register(golang.Backend{})
	generator.Register(python.Backend{})
	generator.Register(typescript.Backend{})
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
