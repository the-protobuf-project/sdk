// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rust

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
)

// workspace writes librarian's monorepo into dir.
func (g *gen) workspace(dir string) error {
	write := func(rel string, b []byte) error {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		return os.WriteFile(p, b, 0o644)
	}
	// The descriptors, and a placeholder per file.
	set := &descriptorpb.FileDescriptorSet{File: g.in.Request.GetProtoFile()}
	b, err := proto.Marshal(set)
	if err != nil {
		return err
	}
	if err := write("descriptors.binpb", b); err != nil {
		return err
	}
	for _, f := range set.File {
		if err := write("protos/"+f.GetName(), []byte("// Compiled by buf: protoc-gen-sdk answers protoc from its descriptors.\n")); err != nil {
			return err
		}
	}
	// A service config per package.
	for _, p := range g.v.Packages {
		var y strings.Builder
		fmt.Fprintf(&y, "type: google.api.Service\nconfig_version: 3\nname: %s\ntitle: %q\n", p.DefaultHost, g.cfg.Title)
		if len(p.Services) > 0 {
			y.WriteString("apis:\n")
			for _, s := range p.Services {
				fmt.Fprintf(&y, "  - name: %s\n", s)
			}
		}
		if d := strings.TrimSpace(g.cfg.Description); d != "" {
			fmt.Fprintf(&y, "documentation:\n  summary: %q\n", d)
		}
		if err := write("protos/"+p.APIPath+"/protoc_gen_sdk.yaml", []byte(y.String())); err != nil {
			return err
		}
	}
	if err := write("librarian.yaml", g.librarianYAML(dir)); err != nil {
		return err
	}
	if err := write("Cargo.toml", g.workspaceToml(nil, false)); err != nil {
		return err
	}
	// bin/protoc is this executable.
	self, err := os.Executable()
	if err != nil {
		return err
	}
	protoc := filepath.Join(dir, "bin", "protoc")
	if runtime.GOOS == "windows" {
		protoc += ".exe"
	}
	if err := os.MkdirAll(filepath.Dir(protoc), 0o755); err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		b, err := os.ReadFile(self)
		if err != nil {
			return err
		}
		return os.WriteFile(protoc, b, 0o755)
	}
	return os.Symlink(self, protoc)
}

// librarianYAML is the monorepo's librarian.yaml.
func (g *gen) librarianYAML(dir string) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "language: rust\nsources:\n  googleapis:\n    dir: %q\ndefault:\n  output: gapic/\n  rust:\n    package_dependencies:\n", filepath.Join(dir, "protos"))
	mapped := map[string]bool{}
	dep := func(name, pkg, source, extra string) {
		fmt.Fprintf(&b, "      - name: %s\n        package: %s\n", name, pkg)
		if source != "" {
			fmt.Fprintf(&b, "        source: %s\n", source)
			mapped[source] = true
		}
		if extra != "" {
			fmt.Fprintf(&b, "        %s\n", extra)
		}
	}
	for _, c := range googleCrates {
		dep(c.name, c.pkg, c.source, c.extra)
	}
	for _, p := range g.v.Packages {
		dep(p.Crate, p.Crate, p.Proto, "")
	}
	// Packages no crate holds: their files only declare annotations.
	var others []string
	for _, f := range g.in.Request.GetProtoFile() {
		if pkg := f.GetPackage(); pkg != "" && !mapped[pkg] && !contains(others, pkg) {
			others = append(others, pkg)
		}
	}
	sort.Strings(others)
	for _, pkg := range others {
		fmt.Fprintf(&b, "      - name: %s\n        source: %s\n        ignore: true\n", strings.ReplaceAll(pkg, ".", "-"), pkg)
	}
	b.WriteString("    disabled_rustdoc_warnings:\n      - bare_urls\n      - broken_intra_doc_links\n      - invalid_html_tags\n      - redundant_explicit_links\n")
	b.WriteString("    generate_setter_samples: \"false\"\n    generate_rpc_samples: \"false\"\n")
	b.WriteString("libraries:\n")
	for _, p := range g.v.Packages {
		fmt.Fprintf(&b, "  - name: %s\n    version: 0.0.0\n    copyright_year: \"2026\"\n    output: gapic/%s\n    rust:\n      default_transport: grpc\n      include_grpc_only_methods: true\n    apis:\n      - path: %s\n", p.Crate, p.Crate, p.APIPath)
	}
	return []byte(b.String())
}
