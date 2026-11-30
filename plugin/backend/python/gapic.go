// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package python

// gapic.go runs protoc-gen-python_gapic, Google's GAPIC generator for
// Python, as a subprocess, once per proto package of the API, and keeps
// what it writes for that package — the proto-plus types, the clients and
// their gRPC transports — under src/<module>/_gapic/, as GAPIC writes it.
//
// Why a subprocess with a constructed CodeGeneratorRequest, rather than a
// second plugin entry in the user's buf.gen.yaml:
//
//   - GAPIC Python generates one proto package per run (its naming refuses
//     packages without a common root), and must be told which other
//     packages are proto-plus too (proto-plus-deps), or it imports them as
//     protoc's _pb2 modules that the SDK does not have. In buf.gen.yaml that
//     is a plugin entry per package, each listing all the others, kept in
//     sync with sdk.yaml by hand.
//   - GAPIC writes absolute imports of its own package path ("from
//     acme.shop_v1.types import shop"). The SDK keeps GAPIC internal, under
//     <module>._gapic, so those imports are re-rooted there: only the
//     orchestrating plugin sees every package's output to do that.
//   - The facade is generated against GAPIC's client classes, which are
//     checked to exist in its output, failing loudly if its shape changes.
//
// The only changes to GAPIC's files: imports of the API's packages are
// re-rooted under <module>._gapic, Google's license header becomes the
// SDK's, and what is not the package itself (setup.py, docs, tests,
// samples, the unversioned alias package) is left out.

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/pluginpb"
)

// runGAPIC generates one package.
func (g *gen) runGAPIC(p *pkgView) ([]genFile, error) {
	req := proto.Clone(g.in.Request).(*pluginpb.CodeGeneratorRequest)
	req.FileToGenerate = append([]string(nil), p.Files...)
	dropDefinedResourceDefinitions(req)
	params := []string{"transport=grpc"}
	var deps []string
	for _, o := range g.v.Packages {
		if o.Proto != p.Proto {
			deps = append(deps, o.Proto)
		}
	}
	if len(deps) > 0 {
		params = append(params, "proto-plus-deps="+strings.Join(deps, "+"))
	}
	if sc := g.pyCfg.GAPIC.ServiceConfig; sc != "" {
		if !filepath.IsAbs(sc) {
			sc = filepath.Join(g.cfg.Dir, sc)
		}
		params = append(params, "retry-config="+sc)
	}
	req.Parameter = proto.String(strings.Join(params, ","))
	in, err := proto.Marshal(req)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(g.gapicPlugin)
	cmd.Stdin = bytes.NewReader(in)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("sdk: python: GAPIC (%s) on %s: %v\n%s", g.gapicPlugin, p.Proto, err, stderr.String())
	}
	resp := &pluginpb.CodeGeneratorResponse{}
	if err := proto.Unmarshal(stdout.Bytes(), resp); err != nil {
		return nil, fmt.Errorf("sdk: python: GAPIC response: %w", err)
	}
	if resp.Error != nil {
		return nil, fmt.Errorf("sdk: python: GAPIC on %s: %s", p.Proto, resp.GetError())
	}
	var merged []*pluginpb.CodeGeneratorResponse_File
	for _, f := range resp.File {
		if f.GetName() == "" && len(merged) > 0 {
			last := merged[len(merged)-1]
			last.Content = proto.String(last.GetContent() + f.GetContent())
			continue
		}
		if f.GetInsertionPoint() != "" {
			return nil, fmt.Errorf("sdk: python: GAPIC wrote to insertion point %s of %s, which protoc-gen-sdk does not support", f.GetInsertionPoint(), f.GetName())
		}
		merged = append(merged, &pluginpb.CodeGeneratorResponse_File{Name: proto.String(f.GetName()), Content: proto.String(f.GetContent())})
	}
	if dump := os.Getenv("PROTOC_GEN_SDK_DUMP_GAPIC"); dump != "" {
		for _, f := range merged {
			dst := filepath.Join(dump, "python", f.GetName())
			_ = os.MkdirAll(filepath.Dir(dst), 0o755)
			_ = os.WriteFile(dst, []byte(f.GetContent()), 0o644)
		}
	}
	own := strings.ReplaceAll(p.GAPIC, ".", "/") + "/"
	var out []genFile
	for _, f := range merged {
		name := f.GetName()
		if !strings.HasPrefix(name, own) || (!strings.HasSuffix(name, ".py") && path.Base(name) != "py.typed") {
			continue // setup.py, docs, tests, samples, the unversioned alias package
		}
		src := g.rewriteGAPIC(f.GetContent())
		out = append(out, genFile{path: "src/" + g.pyCfg.Module + "/_gapic/" + name, content: []byte(src)})
	}
	if err := g.checkGAPIC(p, out); err != nil {
		return nil, err
	}
	return out, nil
}

// gapicHeader is GAPIC's license header.
var gapicHeader = regexp.MustCompile(`(?s)\A(# -\*- coding: utf-8 -\*-\n)?# Copyright \d+ Google LLC\n(#.*?\n)*?# limitations under the License\.\n#\n`)

// rewriteGAPIC re-roots the imports of the API's packages under
// <module>._gapic and replaces the license header.
func (g *gen) rewriteGAPIC(src string) string {
	if h := g.licenseHeader(); h != "" {
		src = gapicHeader.ReplaceAllLiteralString(src, h)
	} else {
		src = gapicHeader.ReplaceAllLiteralString(src, "")
	}
	for _, re := range g.rerootREs() {
		src = re.re.ReplaceAllString(src, "${1}"+re.to)
	}
	return src
}

type reroot struct {
	re *regexp.Regexp
	to string
}

func (g *gen) rerootREs() []reroot {
	var out []reroot
	for _, p := range g.v.Packages {
		out = append(out, reroot{
			re: regexp.MustCompile(`(?m)(^|[^\w.])` + regexp.QuoteMeta(p.GAPIC) + `\b`),
			to: p.Import,
		})
	}
	return out
}

var classRE = regexp.MustCompile(`(?m)^class (\w+)[(:]`)

// checkGAPIC requires GAPIC's output to have the client and transport
// classes the facade calls.
func (g *gen) checkGAPIC(p *pkgView, files []genFile) error {
	classes := map[string]map[string]bool{}
	for _, f := range files {
		m := map[string]bool{}
		for _, c := range classRE.FindAllStringSubmatch(string(f.content), -1) {
			m[c[1]] = true
		}
		classes[f.path] = m
	}
	for _, s := range g.v.Roots {
		if s.Pkg != p {
			continue
		}
		dir := p.Dir + "/services/" + s.GAPICModule
		for file, class := range map[string]string{
			dir + "/client.py":                  s.GAPICClient,
			dir + "/async_client.py":            s.GAPICAsync,
			dir + "/transports/grpc.py":         s.Transport,
			dir + "/transports/grpc_asyncio.py": s.AsyncTransport,
		} {
			if !classes[file][class] {
				return fmt.Errorf("sdk: python: GAPIC's output for %s has no class %s in %s; is protoc-gen-python_gapic %s installed?", p.Proto, class, file, g.pyCfg.GAPIC.Version)
			}
		}
		for _, m := range s.Methods {
			if !strings.Contains(string(filesByPath(files, dir+"/client.py")), "def "+m.GAPICName+"(") {
				return fmt.Errorf("sdk: python: GAPIC's %s has no method %s for %s", s.GAPICClient, m.GAPICName, m.M.FullName)
			}
		}
	}
	for _, t := range g.v.Types {
		if t.From != "._gapic."+p.GAPIC+".types" {
			continue
		}
		init := filesByPath(files, p.Dir+"/types/__init__.py")
		if !bytes.Contains(init, []byte("'"+t.Class+"'")) {
			return fmt.Errorf("sdk: python: GAPIC's %s/types does not export %s (%s)", p.Proto, t.Class, t.Proto)
		}
	}
	return nil
}

func filesByPath(files []genFile, p string) []byte {
	for _, f := range files {
		if f.path == p {
			return f.content
		}
	}
	return nil
}

// gapicInits adds the __init__.py files of the directories between
// src/<module>/_gapic and GAPIC's packages ("_gapic/acme/__init__.py").
func (g *gen) gapicInits(files []genFile) []genFile {
	have := map[string]bool{}
	for _, f := range files {
		have[f.path] = true
	}
	root := "src/" + g.pyCfg.Module + "/_gapic"
	need := map[string]bool{root + "/__init__.py": true}
	for _, p := range g.v.Packages {
		dir := path.Dir(p.Dir)
		for dir != root && strings.HasPrefix(dir, root) {
			need[dir+"/__init__.py"] = true
			dir = path.Dir(dir)
		}
	}
	var paths []string
	for p := range need {
		if !have[p] {
			paths = append(paths, p)
		}
	}
	sort.Strings(paths)
	var out []genFile
	for _, p := range paths {
		doc := `"""GAPIC's packages, generated by protoc-gen-python_gapic; internal to the SDK."""` + "\n"
		out = append(out, genFile{path: p, content: []byte(g.licenseHeader() + doc)})
	}
	return out
}
