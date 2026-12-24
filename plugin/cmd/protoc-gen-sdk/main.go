// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// protoc-gen-sdk, at its old path: a shim for `go install
// github.com/the-protobuf-project/sdk/plugin/cmd/protoc-gen-sdk`. The program
// is package sdkcmd, which protoc-gen-sdk/ runs too.
package main

import "github.com/the-protobuf-project/sdk/protoc-gen-sdk/sdkcmd"

func main() { sdkcmd.Main() }
