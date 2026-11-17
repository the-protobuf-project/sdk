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
	"regexp"
	"runtime"
	"sort"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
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

var (
	// gapicHeader is librarian's license header, in Rust and TOML.
	gapicRustHeader = regexp.MustCompile(`(?s)\A// Copyright \d+ Google LLC\n(//.*?\n)*?// limitations under the License\.\n`)
	gapicTomlHeader = regexp.MustCompile(`(?s)\A# Copyright \d+ Google LLC\n(#.*?\n)*?# limitations under the License\.\n`)
	workspaceDep    = regexp.MustCompile(`(?m)^([A-Za-z0-9_-]+)(?:\.workspace = true| = \{ workspace = true)`)
	tomlVersion     = regexp.MustCompile(`(?m)^version = "[^"]*"$`)
	tomlDescription = regexp.MustCompile(`(?m)^description = "[^"]*"$`)
)

// rewriteGAPIC replaces librarian's license header with the SDK's, and has
// a crate's Cargo.toml take its version from the workspace.
func (g *gen) rewriteGAPIC(rel string, b []byte) []byte {
	s := string(b)
	switch {
	case strings.HasSuffix(rel, ".rs"):
		s = gapicRustHeader.ReplaceAllLiteralString(s, strings.TrimSuffix(g.licenseHeader("//"), "\n")+"\n")
		if !strings.HasPrefix(s, "//") {
			s = strings.TrimLeft(s, "\n")
		}
		if rel == "src/convert.rs" {
			s = foreignMatchArms(s)
		}
		if rel == "src/lib.rs" {
			// A service without google.api.default_host leaves librarian's
			// default host empty, a URI the GAPIC client refuses even when
			// given an endpoint: the client's host instead.
			s = strings.Replace(s, `const DEFAULT_HOST: &str = "https:///";`,
				fmt.Sprintf(`const DEFAULT_HOST: &str = "https://%s/";`, g.api.Client.Host), 1)
		}
	case rel == "Cargo.toml":
		s = gapicTomlHeader.ReplaceAllLiteralString(s, strings.TrimSuffix(g.licenseHeader("#"), "\n")+"\n")
		s = tomlVersion.ReplaceAllLiteralString(s, "version.workspace = true")
		s = tomlDescription.ReplaceAllLiteralString(s, fmt.Sprintf("description = %q", "GAPIC client of "+g.cfg.Title+", internal to the "+g.rCfg.Crate+" crate"))
		if !strings.Contains(s, "\n[lints]\n") {
			s = strings.Replace(s, "\n[dependencies]\n", "\n[lints]\nworkspace = true\n\n[dependencies]\n", 1)
		}
	}
	return []byte(s)
}

// foreignImpl is the header of a ToProto impl for a type of another crate
// (not crate:: or super::), up to its opening brace.
var foreignImpl = regexp.MustCompile(`(?m)^impl gaxi::prost::ToProto<[^{]*?>\s+for ([a-z_][\w:]*)\s*\{`)

// foreignMatchArms adds a wildcard arm to every match on a type of another
// crate in librarian's prost conversions. librarian matches such a oneof
// (google.type.DateTime's time_offset) exhaustively, but the other crate
// marks it #[non_exhaustive], which needs a wildcard arm across crates.
func foreignMatchArms(s string) string {
	var out strings.Builder
	for {
		loc := foreignImpl.FindStringSubmatchIndex(s)
		if loc == nil {
			out.WriteString(s)
			return out.String()
		}
		typ := s[loc[2]:loc[3]]
		bodyEnd := matchingBrace(s, loc[1]-1)
		if bodyEnd < 0 {
			out.WriteString(s)
			return out.String()
		}
		body := s[loc[1]:bodyEnd]
		if !strings.HasPrefix(typ, "crate::") && !strings.HasPrefix(typ, "super::") {
			if i := strings.Index(body, "match self {"); i >= 0 {
				open := i + len("match self {") - 1
				end := matchingBrace(body, open)
				line := body[strings.LastIndex(body[:end], "\n")+1 : end]
				indent := line[:len(line)-len(strings.TrimLeft(line, " "))]
				arm := indent + "    #[allow(unreachable_patterns)]\n" + indent + "    _ => Err(gaxi::prost::ConvertError::Unimplemented),\n"
				lineStart := strings.LastIndex(body[:end], "\n") + 1
				body = body[:lineStart] + arm + body[lineStart:]
			}
		}
		out.WriteString(s[:loc[1]] + body)
		s = s[bodyEnd:]
	}
}

// matchingBrace is the index of the brace closing the one at open.
func matchingBrace(s string, open int) int {
	depth := 0
	for i := open; i < len(s); i++ {
		switch s[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

// checkGAPIC requires librarian's output to have the clients the facade
// calls, with their methods.
func (g *gen) checkGAPIC(files []genFile) error {
	text := func(p string) string {
		for _, f := range files {
			if f.path == p {
				return string(f.content)
			}
		}
		return ""
	}
	for _, s := range g.v.All {
		client := text(s.Pkg.Dir + "/src/client.rs")
		if !strings.Contains(client, "pub struct "+s.GAPIC+" {") {
			return fmt.Errorf("sdk: rust: librarian's %s has no client %s; is librarian %s installed?", s.Pkg.Crate, s.GAPIC, g.rCfg.GAPIC.Version)
		}
		for _, m := range s.Methods {
			if !regexp.MustCompile(`pub fn ` + regexp.QuoteMeta(m.GAPICName) + `\(\s*&self`).MatchString(client) {
				return fmt.Errorf("sdk: rust: librarian's %s has no method %s for %s", s.GAPIC, m.GAPICName, m.M.FullName)
			}
		}
	}
	for _, t := range g.v.Types {
		var p *pkgView
		for _, o := range g.v.Packages {
			if o.Lib == t.Lib {
				p = o
			}
		}
		kind := "struct"
		if t.Enum {
			kind = "enum"
		}
		if !strings.Contains(text(p.Dir+"/src/model.rs"), "pub "+kind+" "+t.Class+" {") {
			return fmt.Errorf("sdk: rust: librarian's %s has no %s %s (%s)", p.Crate, kind, t.Class, t.Proto)
		}
	}
	return nil
}
