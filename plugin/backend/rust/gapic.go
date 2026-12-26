// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rust

// gapic.go runs librarian, Google's Rust GAPIC generator, as a subprocess,
// once per proto package of the API, and keeps the crate it writes for each
// under gapic/<crate>/, as librarian writes it.
//
// librarian is not a protoc plugin but a tool for a monorepo: it reads
// librarian.yaml, compiles .proto sources with protoc, and writes one crate
// per proto package into a Cargo workspace. So each run builds that
// monorepo in a temporary directory:
//
//   - protos/: a placeholder for every file buf compiled (librarian lists
//     the files of an API by their directory), and a google.api.Service
//     YAML per package (its title and default host);
//   - bin/protoc: protoc-gen-sdk itself, which answers librarian's (and
//     prost-build's) protoc calls from the CodeGeneratorRequest (protoc.go);
//   - librarian.yaml: one library per package, gRPC transport (methods
//     without an HTTP binding included), the Google
//     packages mapped to the published google-cloud-* crates and the API's
//     own packages to their sibling GAPIC crates; packages of no crate
//     (annotations only, such as service.v1) are left unmapped;
//   - Cargo.toml: the workspace the crates inherit from (workspaceToml).
//
// librarian formats its crates with cargo fmt and taplo, and its gRPC
// methods' prost types are built with cargo, so generating needs cargo,
// rustfmt and taplo, and the crates.io index.
//
// The only changes to librarian's files: Google's license header becomes
// the SDK's, versions come from the workspace, and the README and
// .repo-metadata.json (Google Cloud's) are left out.

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// googleCrates are the Google packages librarian maps to published crates
// (google-cloud-rust's librarian.yaml), and the Rust crates its generated
// code uses: name, crates.io package, proto package (empty for non-proto
// dependencies), extra librarian keys.
var googleCrates = []struct{ name, pkg, source, extra string }{
	{"async-trait", "async-trait", "", "used_if: services"},
	{"bytes", "bytes", "", "force_used: true"},
	{"gaxi", "google-cloud-gax-internal", "", "feature: _internal-http-client\n        used_if: services"},
	{"google-cloud-api", "google-cloud-api", "google.api", ""},
	{"google-cloud-gax", "google-cloud-gax", "", "used_if: services"},
	{"google-cloud-iam-v1", "google-cloud-iam-v1", "google.iam.v1", ""},
	{"google-cloud-location", "google-cloud-location", "google.cloud.location", ""},
	{"google-cloud-logging-type", "google-cloud-logging-type", "google.logging.type", ""},
	{"google-cloud-longrunning", "google-cloud-longrunning", "google.longrunning", ""},
	{"google-cloud-lro", "google-cloud-lro", "", "used_if: lro"},
	{"google-cloud-rpc", "google-cloud-rpc", "google.rpc", ""},
	{"google-cloud-rpc-context", "google-cloud-rpc-context", "google.rpc.context", ""},
	{"google-cloud-type", "google-cloud-type", "google.type", ""},
	{"google-geo-type", "google-geo-type", "google.geo.type", ""},
	{"http", "http", "", "used_if: streaming"},
	{"prost", "prost", "", "used_if: streaming"},
	{"prost-types", "prost-types", "", "used_if: streaming"},
	{"serde", "serde", "", "force_used: true"},
	{"serde_json", "serde_json", "", "force_used: true"},
	{"serde_with", "serde_with", "", "force_used: true"},
	{"tracing", "tracing", "", "used_if: services"},
	{"uuid", "uuid", "", "used_if: autopopulated"},
	{"wkt", "google-cloud-wkt", "google.protobuf", "force_used: true"},
}

// runLibrarian generates every package's GAPIC crate.
func (g *gen) runLibrarian() ([]genFile, error) {
	tmp, err := os.MkdirTemp("", "protoc-gen-sdk-rust-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	if err := g.workspace(tmp); err != nil {
		return nil, err
	}
	env := append(os.Environ(),
		"PATH="+filepath.Join(tmp, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"),
		ProtocEnv+"="+filepath.Join(tmp, "descriptors.binpb"))
	// One library at a time: librarian adds each new crate to the
	// workspace with cargo new, which does not take concurrent edits.
	for _, p := range g.v.Packages {
		cmd := exec.Command(g.librarian, "generate", p.Crate)
		cmd.Dir, cmd.Env = tmp, env
		var out bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &out
		if err := cmd.Run(); err != nil {
			return nil, fmt.Errorf("sdk: rust: librarian (%s) on %s: %v\n%s", g.librarian, p.Proto, err, out.String())
		}
	}
	if dump := os.Getenv("PROTOC_GEN_SDK_DUMP_GAPIC"); dump != "" {
		_ = os.CopyFS(filepath.Join(dump, "rust"), os.DirFS(filepath.Join(tmp, "gapic")))
	}
	var files []genFile
	for _, p := range g.v.Packages {
		dir := filepath.Join(tmp, "gapic", p.Crate)
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(dir, path)
			rel = filepath.ToSlash(rel)
			if d.IsDir() {
				if rel == "target" {
					return filepath.SkipDir
				}
				return nil
			}
			if rel == "README.md" || rel == ".repo-metadata.json" {
				return nil
			}
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			files = append(files, genFile{path: p.Dir + "/" + rel, content: g.rewriteGAPIC(rel, b)})
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("sdk: rust: librarian's output for %s: %w", p.Proto, err)
		}
		readme, err := g.render(nil, "gapic/README.md.tmpl", struct {
			*view
			P *pkgView
		}{g.v, p})
		if err != nil {
			return nil, err
		}
		files = append(files, genFile{path: p.Dir + "/README.md", content: readme})
	}
	g.gapicDeps = map[string]bool{}
	for _, f := range files {
		if strings.HasSuffix(f.path, "/Cargo.toml") {
			for _, m := range workspaceDep.FindAllStringSubmatch(string(f.content), -1) {
				g.gapicDeps[m[1]] = true
			}
		}
	}
	if err := g.checkGAPIC(files); err != nil {
		return nil, err
	}
	sort.Slice(files, func(i, j int) bool { return files[i].path < files[j].path })
	return files, nil
}
