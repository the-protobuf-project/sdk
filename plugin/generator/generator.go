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
