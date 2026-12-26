// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

import (
	"sort"
	"strings"

	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/sdk/plugin/ir"
)

// shortNames gives every proto package a short directory name: its last
// non-version element, widened with earlier elements when two packages
// would share one.
func shortNames(pkgs []string) map[string]string {
	sort.Strings(pkgs)
	out := map[string]string{}
	taken := map[string]bool{}
	for _, pp := range pkgs {
		segs := strings.Split(pp, ".")
		if n := len(segs); n > 1 && versionSeg.MatchString(segs[n-1]) {
			segs = segs[:n-1]
		}
		name := ""
		for i := len(segs) - 1; i >= 0; i-- {
			name = strings.ToLower(strings.ReplaceAll(segs[i], "_", "")) + name
			if !taken[name] {
				break
			}
		}
		taken[name] = true
		out[pp] = name
	}
	return out
}

func (g *gen) gapicPackages() []*gapicPackage {
	var pkgs []string
	byProto := map[string]*gapicPackage{}
	for _, s := range g.api.Services {
		if byProto[s.Package] == nil {
			byProto[s.Package] = &gapicPackage{ProtoPackage: s.Package, Clients: map[string]*gapicClient{}}
			pkgs = append(pkgs, s.Package)
		}
		p := byProto[s.Package]
		if !contains(p.Files, s.File) {
			p.Files = append(p.Files, s.File)
		}
	}
	names := shortNames(append([]string(nil), pkgs...))
	var out []*gapicPackage
	for _, pp := range pkgs {
		p := byProto[pp]
		p.Name = names[pp]
		sort.Strings(p.Files)
		out = append(out, p)
	}
	return out
}

// services are the selected services of a package, by simple name.
func (g *gen) services(p *gapicPackage) []*ir.Service {
	var out []*ir.Service
	for _, s := range g.api.Services {
		if s.Package == p.ProtoPackage {
			out = append(out, s)
		}
	}
	return out
}

// computeClients fills a package's clients by GAPIC TypeScript's naming
// rules, when GAPIC is not run: <Service>Client in <service_snake>_client.ts,
// the inner calls the RPCs in lowerCamelCase, and the methods the IR pages
// paged.
func (g *gen) computeClients(p *gapicPackage) {
	for _, s := range g.services(p) {
		c := &gapicClient{
			Class: s.ProtoName + "Client",
			File:  "internal/gapic/" + p.Name + "/" + ir.Snake(s.ProtoName) + "_client",
			Calls: map[string]string{}, Paged: map[string]bool{},
		}
		for _, m := range g.serviceRPCs(s) {
			c.Calls[m.RPC] = lowerFirst(m.RPC)
			if m.Pagination != nil {
				c.Paged[m.RPC] = true
			}
		}
		p.Clients[s.ProtoName] = c
	}
}

// serviceRPCs are every method of a service node and its children.
func (g *gen) serviceRPCs(s *ir.Service) []*ir.Method {
	var out []*ir.Method
	var walk func(*ir.Service)
	walk = func(n *ir.Service) {
		out = append(out, n.Methods...)
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(s)
	return out
}

// trimServices leaves only the package's selected services in the request
// (GAPIC reads the services of every file it is given, writes a client for every service of a file, and
// refuses one without google.api.default_host), and gives each selected
// service without a default host the client's.
func (g *gen) trimServices(req *pluginpb.CodeGeneratorRequest, p *gapicPackage) {
	selected := map[string]bool{}
	for _, s := range g.services(p) {
		selected[s.Proto] = true
	}
	for _, f := range req.GetProtoFile() {
		var keep []*descriptorpb.ServiceDescriptorProto
		for _, sd := range f.GetService() {
			full := sd.GetName()
			if f.GetPackage() != "" {
				full = f.GetPackage() + "." + full
			}
			if !selected[full] {
				continue
			}
			if sd.Options == nil {
				sd.Options = &descriptorpb.ServiceOptions{}
			}
			if h, _ := proto.GetExtension(sd.Options, annotations.E_DefaultHost).(string); h == "" {
				proto.SetExtension(sd.Options, annotations.E_DefaultHost, g.api.Client.Host)
			}
			keep = append(keep, sd)
		}
		f.Service = keep
	}
}
