// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package generator is protoc-gen-sdk's driver: it reads the plugin
// parameters and sdk.yaml, builds the IR, and runs the backend lang= names.
package generator

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/sdk/plugin/backend"
	"github.com/the-protobuf-project/sdk/plugin/config"
	"github.com/the-protobuf-project/sdk/plugin/ir"
)

// Backends are the languages, by lang= value.
var Backends = map[string]backend.Backend{}

// Register adds a backend.
func Register(b backend.Backend) { Backends[b.Name()] = b }

// Params are the plugin parameters: lang (go, typescript, python, or ir to
// write the IR as ir.json), config (path to sdk.yaml), references (images to
// read services from, colon-separated, instead of sdk.yaml's), and
// backend-specific ones passed through.
type Params struct {
	Lang       string
	Config     string
	References []string
	Extra      map[string]string
}

// ParseParams splits "lang=go,config=sdk.yaml,gapic=..." into Params.
func ParseParams(s string) (Params, error) {
	p := Params{Extra: map[string]string{}}
	for _, kv := range strings.Split(s, ",") {
		kv = strings.TrimSpace(kv)
		if kv == "" {
			continue
		}
		k, v, _ := strings.Cut(kv, "=")
		switch k {
		case "lang":
			p.Lang = v
		case "config":
			p.Config = v
		case "references":
			p.References = append(p.References, strings.Split(v, ":")...)
		default:
			p.Extra[k] = v
		}
	}
	if p.Lang == "" {
		return p, fmt.Errorf("sdk: no lang= parameter; one of %s, ir", strings.Join(names(), ", "))
	}
	return p, nil
}

func names() []string {
	var ns []string
	for n := range Backends {
		ns = append(ns, n)
	}
	sort.Strings(ns)
	return ns
}

// Run handles one CodeGeneratorRequest.
func Run(req *pluginpb.CodeGeneratorRequest, version string) *pluginpb.CodeGeneratorResponse {
	files, err := Generate(req, version)
	resp := &pluginpb.CodeGeneratorResponse{
		SupportedFeatures: proto.Uint64(uint64(pluginpb.CodeGeneratorResponse_FEATURE_PROTO3_OPTIONAL)),
	}
	if err != nil {
		resp.Error = proto.String(err.Error())
		return resp
	}
	for _, f := range files {
		resp.File = append(resp.File, &pluginpb.CodeGeneratorResponse_File{
			Name: proto.String(f.Path), Content: proto.String(string(f.Content)),
		})
	}
	return resp
}

// Generate builds the IR and runs the backend, returning the files sorted by
// path.
func Generate(req *pluginpb.CodeGeneratorRequest, version string) ([]backend.File, error) {
	p, err := ParseParams(req.GetParameter())
	if err != nil {
		return nil, err
	}
	cfg, err := config.Load(p.Config)
	if err != nil {
		return nil, err
	}
	return GenerateWith(req, cfg, p, version)
}

// GenerateWith is Generate with the config already loaded.
func GenerateWith(req *pluginpb.CodeGeneratorRequest, cfg *config.SDK, p Params, version string) ([]backend.File, error) {
	var b backend.Backend
	var reserved []string
	flatten := p.Lang == "ir"
	if p.Lang != "ir" {
		var ok bool
		if b, ok = Backends[p.Lang]; !ok {
			return nil, fmt.Errorf("sdk: lang=%s: no such backend; one of %s, ir", p.Lang, strings.Join(names(), ", "))
		}
		reserved = b.Reserved(cfg)
		flatten = b.Flatten()
	}
	req, err := withReferences(req, cfg, p)
	if err != nil {
		return nil, err
	}
	api, err := ir.Build(req.GetProtoFile(), req.GetFileToGenerate(), cfg, ir.Options{Reserved: reserved, Flatten: flatten})
	if err != nil {
		return nil, err
	}
	for _, w := range api.Warnings {
		fmt.Fprintln(os.Stderr, "protoc-gen-sdk: warning:", w)
	}
	if b == nil {
		j, err := json.MarshalIndent(api, "", "  ")
		if err != nil {
			return nil, err
		}
		return []backend.File{{Path: "ir.json", Content: append(j, '\n')}}, nil
	}
	files, err := b.Generate(&backend.Input{API: api, Config: cfg, Request: req, Version: version, Params: p.Extra})
	if err != nil {
		return nil, err
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	for i := 1; i < len(files); i++ {
		if files[i].Path == files[i-1].Path {
			return nil, fmt.Errorf("sdk: internal error: %s generated twice", files[i].Path)
		}
	}
	return files, nil
}

// withReferences adds the files of the reference images (descriptor sets,
// `buf build <module> -o <image>`) the request does not carry, in
// dependency order: buf runs a plugin once per input, so an SDK covering
// services of several modules reads all but one from images, as protokit's
// References do.
func withReferences(req *pluginpb.CodeGeneratorRequest, cfg *config.SDK, p Params) (*pluginpb.CodeGeneratorRequest, error) {
	paths := p.References
	if len(paths) == 0 {
		for _, r := range cfg.Source.References {
			img := r.Image
			if !filepath.IsAbs(img) {
				img = filepath.Join(cfg.Dir, img)
			}
			paths = append(paths, img)
		}
	}
	if len(paths) == 0 {
		return req, nil
	}
	have := map[string]*descriptorpb.FileDescriptorProto{}
	var order []string
	for _, f := range req.GetProtoFile() {
		have[f.GetName()] = f
		order = append(order, f.GetName())
	}
	for _, path := range paths {
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("sdk: reference image: %w (build it with buf build <module> -o %s)", err, path)
		}
		set := &descriptorpb.FileDescriptorSet{}
		if err := proto.Unmarshal(b, set); err != nil {
			return nil, fmt.Errorf("sdk: reference image %s: %w", path, err)
		}
		for _, f := range set.GetFile() {
			if _, ok := have[f.GetName()]; !ok {
				have[f.GetName()] = f
				order = append(order, f.GetName())
			}
		}
	}
	// Topological order: every file after its dependencies.
	out := proto.Clone(req).(*pluginpb.CodeGeneratorRequest)
	out.ProtoFile = nil
	done := map[string]bool{}
	var visit func(name string) error
	visit = func(name string) error {
		if done[name] {
			return nil
		}
		f, ok := have[name]
		if !ok {
			return fmt.Errorf("sdk: %s is imported but in neither the input nor a reference image", name)
		}
		done[name] = true
		for _, d := range f.GetDependency() {
			if err := visit(d); err != nil {
				return err
			}
		}
		out.ProtoFile = append(out.ProtoFile, f)
		return nil
	}
	for _, name := range order {
		if err := visit(name); err != nil {
			return nil, err
		}
	}
	return out, nil
}
