// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rust

import (
	"fmt"
	"regexp"
	"strings"
)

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
