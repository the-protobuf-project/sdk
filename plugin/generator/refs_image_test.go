// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/the-protobuf-project/sdk/internal/testproto"
)

// TestRefsImageIsCurrent: the reference image of refs-two-modules, which
// kiln plugin test reads (its sdk.yaml names billing.binpb), is what kiln
// builds from refs/billing now. Rebuild it with
//
//	kiln --emit=descriptors=billing.binpb -I refs/billing refs/billing
//
// in protoc-gen-sdk/testdata/_cases/refs-two-modules.
func TestRefsImageIsCurrent(t *testing.T) {
	dir := filepath.Join("..", "..", "protoc-gen-sdk", "testdata", "_cases", "refs-two-modules")
	built := filepath.Join(t.TempDir(), "billing.binpb")
	testproto.Image(t, built, filepath.Join(dir, "refs", "billing"))
	got, _ := os.ReadFile(built)
	want, err := os.ReadFile(filepath.Join(dir, "billing.binpb"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("billing.binpb is out of date: rebuild it with kiln --emit=descriptors")
	}
}
