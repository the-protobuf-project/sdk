// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/sdk/internal/testproto"
	"github.com/the-protobuf-project/sdk/plugin/version"
)

func TestKilnOlder(t *testing.T) {
	tests := []struct {
		got  string
		want bool
	}{
		{"0.3.0", true},
		{"v0.4.2", true},
		{"0.4.3", false},
		{"v0.4.3", false},
		{"0.4.4", false},
		{"0.10.0", false},
		{"1.0.0", false},
		{"", false},
		{"dev", false},
		{"0.4.3-rc1", true}, // a pre-release is older than its release
		{"0.4.4-0.20261225", false},
	}
	for _, tt := range tests {
		if got := kilnOlder(tt.got, "0.4.3"); got != tt.want {
			t.Errorf("kilnOlder(%q, 0.4.3) = %v, want %v", tt.got, got, tt.want)
		}
	}
}

// TestKilnPasses: the kiln that runs the tests (KILN, else PATH) is not older
// than the one the plugin is built for, on a request that names no Context.
func TestKilnPasses(t *testing.T) {
	kiln, err := plugin.FindKiln()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("KILN", kiln)
	t.Setenv("KILN_PLUGIN_CACHE", "off")
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.proto"), []byte("syntax = \"proto3\";\npackage a.v1;\nmessage M {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	req := testproto.Request(t, dir, nil, "")
	g, err := plugin.NewGen(req)
	if err != nil {
		t.Fatal(err)
	}
	c, err := g.Context()
	if err != nil {
		t.Fatal(err)
	}
	if err := checkKiln(g); err != nil {
		t.Errorf("kiln %s: %v", c.GetKilnVersion(), err)
	}
}

// TestKilnMinimumAccepted: the minimum itself, the pin and a newer kiln pass;
// the one before the minimum does not.
func TestKilnMinimumAccepted(t *testing.T) {
	for _, v := range []string{version.MinKilnVersion, version.KilnVersion, "0.5.0"} {
		if err := checkKilnVersion(v); err != nil {
			t.Errorf("kiln %s refused: %v", v, err)
		}
	}
	if checkKilnVersion("0.4.2") == nil {
		t.Error("kiln 0.4.2 accepted, want refused")
	}
}

func TestKilnRefusalText(t *testing.T) {
	err := checkKilnVersion("0.3.0")
	want := "sdk: kiln 0.3.0 is older than " + version.MinKilnVersion + ", which this plugin needs: install kiln " + version.KilnVersion + " (\"brew install --cask the-protobuf-project/tap/kiln@" + version.KilnVersion + "\""
	if err == nil || !strings.HasPrefix(err.Error(), want) {
		t.Errorf("err = %v, want prefix %q", err, want)
	}
}
