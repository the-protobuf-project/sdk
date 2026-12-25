// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

// protos.go writes what GAPIC's clients load at run time instead of the
// output of GAPIC's compileProtos build step (pbjs over the .proto sources,
// which protoc-gen-sdk does not have):
//
//   - src/internal/gapic/protos.json: the protobuf.js JSON descriptors of the
//     selected services and every type they reach, with the
//     google.api.http bindings the fallback (REST) transport sends along,
//     as `pbjs -t json` writes them (options and parsedOptions);
//   - src/internal/gapic/protos.ts: the protos.<package>.I<Message>
//     interfaces GAPIC's clients name in their signatures, as open records:
//     the SDK's own types (src/types.ts) are what callers see, and the
//     facade casts at the boundary.

import (
	"encoding/json"
	"fmt"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// protosFiles renders protos.json and protos.ts.
func (g *gen) protosFiles() ([]genFile, error) {
	reg := g.types.reg
	root := newObj()
	done := map[string]bool{}
	var msgs []protoreflect.MessageDescriptor
	nest := protosNester(root)
	addType := protosAddType(newFeatures(g.in.Gen), done, &msgs, nest)
	// Every selected service, whole: GAPIC's stubs resolve every method of a
	// service, excluded ones too.
	var svcs []protoreflect.ServiceDescriptor
	seenSvc := map[string]bool{}
	for _, s := range g.api.Services {
		if seenSvc[s.Proto] {
			continue
		}
		seenSvc[s.Proto] = true
		d, err := reg.FindDescriptorByName(protoreflect.FullName(s.Proto))
		if err != nil {
			return nil, fmt.Errorf("sdk: typescript: service %s is not in the descriptors", s.Proto)
		}
		svcs = append(svcs, d.(protoreflect.ServiceDescriptor))
	}
	for _, sd := range svcs {
		svc := newObj()
		if host := defaultHost(sd); host != "" {
			svc.set("options", newObj().set("(google.api.default_host)", host))
		}
		methods := newObj()
		for i := 0; i < sd.Methods().Len(); i++ {
			md := sd.Methods().Get(i)
			m := newObj()
			m.set("requestType", string(md.Input().FullName()))
			if md.IsStreamingClient() {
				m.set("requestStream", true)
			}
			m.set("responseType", string(md.Output().FullName()))
			if md.IsStreamingServer() {
				m.set("responseStream", true)
			}
			if rule := httpRule(md); rule != nil {
				opts := newObj()
				parsed := httpRuleObj(rule)
				for _, k := range parsed.keys {
					if k == "additional_bindings" {
						continue
					}
					opts.set("(google.api.http)."+k, parsed.vals[k])
				}
				m.set("options", opts)
				m.set("parsedOptions", []any{newObj().set("(google.api.http)", parsed)})
			}
			methods.set(string(md.Name()), m)
			for _, d := range []protoreflect.Descriptor{md.Input(), md.Output()} {
				if err := addType(d); err != nil {
					return nil, err
				}
			}
		}
		svc.set("methods", methods)
		nest(sd).set(string(sd.Name()), svc)
	}
	sortNested(root)
	js, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return nil, err
	}
	return []genFile{
		{path: "src/internal/gapic/protos.json", content: append(js, '\n')},
		{path: "src/internal/gapic/protos.ts", content: g.protosTS(msgs)},
	}, nil
}
