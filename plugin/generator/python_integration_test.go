// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// python3 finds a Python 3.10 or later: $SDK_PYTHON, else the newest
// python3.x on PATH, else python3.
func python3(t *testing.T) string {
	t.Helper()
	var cands []string
	if p := os.Getenv("SDK_PYTHON"); p != "" {
		cands = append(cands, p)
	}
	for m := 14; m >= 10; m-- {
		cands = append(cands, fmt.Sprintf("python3.%d", m))
	}
	cands = append(cands, "python3")
	for _, c := range cands {
		path, err := exec.LookPath(c)
		if err != nil {
			continue
		}
		out, err := exec.Command(path, "-c", "import sys; print(sys.version_info[1])").Output()
		if err != nil {
			continue
		}
		if minor, _ := strconv.Atoi(strings.TrimSpace(string(out))); minor >= 10 {
			return path
		}
	}
	return ""
}

// TestIntegrationPythonSDK generates acme's Python SDK with
// protoc-gen-python_gapic, then in a virtual environment runs
// pip install -e .[dev], pytest (every method against a fake gRPC server),
// ruff check and mypy. It needs the plugin on PATH, Python 3.10+ and the
// package index (pip); it is skipped with -short or without them.
func TestIntegrationPythonSDK(t *testing.T) {
	if testing.Short() {
		t.Skip("-short")
	}
	if _, err := exec.LookPath("protoc-gen-python_gapic"); err != nil {
		t.Skip("protoc-gen-python_gapic not on PATH (brew install the-protobuf-project/tap/protoc-gen-python-gapic, or pip install gapic-generator)")
	}
	py := python3(t)
	if py == "" {
		t.Skip("no Python 3.10 or later on PATH (python3.x, or set SDK_PYTHON)")
	}
	files := generate(t, filepath.Join("..", "..", "testdata", "python", "acme"), "python")
	out := t.TempDir()
	var gapic int
	for _, f := range files {
		p := filepath.Join(out, filepath.FromSlash(f.Path))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, f.Content, 0o644); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(f.Path, "/_gapic/") {
			gapic++
		}
	}
	if gapic == 0 {
		t.Fatal("GAPIC wrote nothing under _gapic")
	}
	venv := filepath.Join(out, ".venv")
	bin := filepath.Join(venv, "bin")
	steps := [][]string{
		{py, "-m", "venv", venv},
		{filepath.Join(bin, "python"), "-m", "pip", "install", "-q", "-e", ".[dev]"},
		{filepath.Join(bin, "pytest"), "-q"},
		{filepath.Join(bin, "ruff"), "check", "."},
		{filepath.Join(bin, "mypy")},
	}
	for _, args := range steps {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = out
		cmd.Env = append(os.Environ(), "PIP_DISABLE_PIP_VERSION_CHECK=1")
		b, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", strings.Join(args, " "), err, b)
		}
		if strings.HasSuffix(args[0], "pytest") {
			t.Logf("pytest:\n%s", b)
		}
	}
}

// TestIntegrationPythonResourceDefinition generates, with GAPIC Python, two
// packages of which the first (in file order) declares the second's
// resource type with a file-level google.api.resource_definition (AIP-123,
// AIP-124). GAPIC Python, given both the definition and the resource
// message, refused with "Namespace collision detected for resource type".
func TestIntegrationPythonResourceDefinition(t *testing.T) {
	if testing.Short() {
		t.Skip("-short")
	}
	if _, err := exec.LookPath("protoc-gen-python_gapic"); err != nil {
		t.Skip("protoc-gen-python_gapic not on PATH")
	}
	files := generate(t, filepath.Join("..", "..", "testdata", "gapic", "resource-definition"), "python")
	for _, f := range files {
		if strings.HasSuffix(f.Path, "/_gapic/acme/fleet_v1/services/robot_service/client.py") {
			return
		}
	}
	t.Fatal("GAPIC wrote no client for acme.fleet.v1.RobotService")
}
