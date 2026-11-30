// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator_test

// python_test.go covers the Python backend: goldens for every case under
// testdata/python (gapic=off, so they do not depend on the installed GAPIC),
// determinism, and an integration test that generates acme's Python SDK
// with the real GAPIC plugin and installs, tests, lints and type-checks it
// in a virtual environment.
//
// Regenerate the goldens with: go test ./plugin/generator -run TestPythonGolden -update

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/the-protobuf-project/sdk/plugin/backend/python"
	"github.com/the-protobuf-project/sdk/plugin/generator"
)

func init() { generator.Register(python.Backend{}) }

func pythonCases(t *testing.T) []string {
	t.Helper()
	dirs, err := filepath.Glob(filepath.Join("..", "..", "testdata", "python", "*"))
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no python cases: %v", err)
	}
	return dirs
}

func TestPythonGolden(t *testing.T) {
	for _, dir := range pythonCases(t) {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			files := generate(t, dir, "python", "gapic=off")
			compare(t, filepath.Join(dir, "golden", "python"), files)
		})
	}
}

func TestPythonDeterminism(t *testing.T) {
	for _, dir := range pythonCases(t) {
		a := generate(t, dir, "python", "gapic=off")
		b := generate(t, dir, "python", "gapic=off")
		if len(a) != len(b) {
			t.Fatalf("%d files, then %d", len(a), len(b))
		}
		for i := range a {
			if a[i].Path != b[i].Path || !bytes.Equal(a[i].Content, b[i].Content) {
				t.Fatalf("%s differs between runs", a[i].Path)
			}
		}
	}
}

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

// TestPythonRefusals checks what the Python backend refuses: the package
// root holds every type, so unresolved collisions fail with the sdk.yaml
// fix; a client name taking an API type's name fails too.
func TestPythonRefusals(t *testing.T) {
	dir := filepath.Join("..", "..", "testdata", "python", "acme")
	example := filepath.Join("..", "..", "examples", "acme")
	base, err := os.ReadFile(filepath.Join(dir, "sdk.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct{ name, from, to, want string }{
		{"collision", "    - {package: acme.inventory.v1, prefix: Inventory}\n", "", "Label is declared by acme.inventory.v1.Label, acme.shop.v1.Label"},
		{"client name", "    module: acme\n", "    module: acme\n    client: Shelf\n", "message acme.shop.v1.Shelf takes the name Shelf"},
		{"no python", "  python:\n", "  pythonx:\n", "field pythonx not found"},
		{"old python", "    module: acme\n", "    module: acme\n    python_version: \"3.9\"\n", "older than 3.10"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			y := strings.Replace(string(base), tt.from, tt.to, 1)
			if y == string(base) {
				t.Fatalf("the edit %q does not apply", tt.from)
			}
			tmp := t.TempDir()
			if err := os.WriteFile(filepath.Join(tmp, "sdk.yaml"), []byte(y), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.CopyFS(filepath.Join(tmp, "proto"), os.DirFS(filepath.Join(example, "proto"))); err != nil {
				t.Fatal(err)
			}
			if err := os.CopyFS(filepath.Join(tmp, "imports"), os.DirFS(filepath.Join(dir, "imports"))); err != nil {
				t.Fatal(err)
			}
			_, err := run(tmp, "python", "gapic=off")
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want one containing %q", err, tt.want)
			}
		})
	}
}
