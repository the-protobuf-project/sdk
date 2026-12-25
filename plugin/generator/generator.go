// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package generator is protoc-gen-sdk's driver: it reads the plugin
// parameters and sdk.yaml, builds the IR, and runs the backend lang= names.
package generator

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/sdk/plugin/backend"
	"github.com/the-protobuf-project/sdk/plugin/config"
	"github.com/the-protobuf-project/sdk/plugin/ir"
)

// Backends are the languages, by lang= value.
var Backends = map[string]backend.Backend{}

// Register adds a backend.
func Register(b backend.Backend) { Backends[b.Name()] = b }

// Run handles one CodeGeneratorRequest.
func Run(req *pluginpb.CodeGeneratorRequest, version string) *pluginpb.CodeGeneratorResponse {
	var files []backend.File
	g, err := plugin.NewGen(req)
	if err == nil {
		files, err = GenerateGen(g, version)
	}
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

// Generate is GenerateGen for a request that no kiln sent: NewGen makes the
// Gen, and asks kiln for the graph only when something reads it.
func Generate(req *pluginpb.CodeGeneratorRequest, version string) ([]backend.File, error) {
	g, err := plugin.NewGen(req)
	if err != nil {
		return nil, err
	}
	return GenerateGen(g, version)
}

// GenerateGen builds the IR and runs the backend, returning the files sorted
// by path. g carries the request and kiln's graph and facts for it. What goes
// to a backend, and on to GAPIC or librarian, is the request without kiln's
// Context: the one protoc sends, byte for byte.
func GenerateGen(g *plugin.Gen, version string) ([]backend.File, error) {
	b, err := plugin.StripContext(g.Request)
	if err != nil {
		return nil, err
	}
	req := &pluginpb.CodeGeneratorRequest{}
	if err := proto.Unmarshal(b, req); err != nil {
		return nil, err
	}
	p, err := ParseParams(req.GetParameter())
	if err != nil {
		return nil, err
	}
	cfg, err := config.Load(p.Config)
	if err != nil {
		return nil, err
	}
	return GenerateWith(g, req, cfg, p, version)
}

// GenerateWith is GenerateGen with the config already loaded and the request
// without the Context (req is g's request).
func GenerateWith(g *plugin.Gen, req *pluginpb.CodeGeneratorRequest, cfg *config.SDK, p Params, version string) ([]backend.File, error) {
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
	merged, err := withReferences(req, cfg, p)
	if err != nil {
		return nil, err
	}
	if merged != req {
		// The Context covers only the files kiln saw: the graph of the
		// request with the images' files is made for that request, once the
		// files are known to link (NewGen's own refusal has another text).
		if err := checkLink(merged); err != nil {
			return nil, err
		}
		req = merged
		if g, err = plugin.NewGen(merged); err != nil {
			return nil, err
		}
	}
	if err := checkKiln(g); err != nil {
		return nil, err
	}
	if err := checkEditions(g, cfg, p.Lang, req.GetFileToGenerate(), p.Extra["gapic"]); err != nil {
		return nil, err
	}
	api, err := ir.Build(g, req.GetFileToGenerate(), cfg, ir.Options{
		Reserved: reserved, Flatten: flatten,
		CheckFiles: func(paths []string) error { return checkProtogen(req, paths) },
	})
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
	files, err := b.Generate(&backend.Input{API: api, Config: cfg, Request: req, Gen: g, Version: version, Params: p.Extra})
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
