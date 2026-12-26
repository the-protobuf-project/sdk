// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// protoc-gen-sdk generates a complete SDK repository per language — client,
// typed errors, pagination, README, docs, examples, tests and CI — from a
// protobuf/AIP API and sdk.yaml, on top of Google's GAPIC generators. See
// package sdkcmd for what it does and takes.
//
//	plugins:
//	  - local: protoc-gen-sdk
//	    out: acme-go
//	    strategy: all
//	    opt: [lang=go, config=sdk.yaml]
package main

import "github.com/the-protobuf-project/sdk/protoc-gen-sdk/sdkcmd"

func main() { sdkcmd.Main() }
