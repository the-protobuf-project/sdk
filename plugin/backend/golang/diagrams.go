// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

// diagrams.go draws the Mermaid diagrams of the README and docs/: how the
// SDK's layers fit together, the API's resource hierarchy, and each
// service's methods.

import (
	"fmt"
	"sort"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/ir"
)

// mermaidID is a node id Mermaid accepts.
func mermaidID(s string) string {
	return strings.NewReplacer(".", "_", "/", "_", "-", "_", " ", "_", "{", "", "}", "").Replace(s)
}

// layersDiagram: your code → the facade services → GAPIC packages → pb
// packages → the server.
func (g *gen) layersDiagram(v *sdkView) string {
	var b strings.Builder
	b.WriteString("flowchart LR\n")
	b.WriteString("  app([Your code]) --> client[\"" + g.pkg + ".Client\"]\n")
	fmt.Fprintf(&b, "  subgraph facade [\"package %s: the SDK\"]\n", g.pkg)
	b.WriteString("    client\n")
	for _, s := range v.Visible {
		fmt.Fprintf(&b, "    %s[\"client.%s<br/>%s\"]\n", mermaidID("svc_"+s.Field), s.Field, s.Type)
	}
	b.WriteString("  end\n")
	b.WriteString("  subgraph gapic [\"internal/gapic: GAPIC clients\"]\n")
	for _, p := range g.gapics {
		fmt.Fprintf(&b, "    %s[\"%s\"]\n", mermaidID("gapic_"+p.Name), p.Name)
	}
	b.WriteString("  end\n")
	b.WriteString("  subgraph pb [\"pb: protobuf messages and gRPC stubs\"]\n")
	for _, p := range g.gapics {
		fmt.Fprintf(&b, "    %s[\"%spb\"]\n", mermaidID("pb_"+p.Name), p.Name)
	}
	b.WriteString("  end\n")
	for _, s := range v.Visible {
		fmt.Fprintf(&b, "  client --> %s\n", mermaidID("svc_"+s.Field))
		fmt.Fprintf(&b, "  %s --> %s\n", mermaidID("svc_"+s.Field), mermaidID("gapic_"+s.GAPIC.Name))
	}
	for _, p := range g.gapics {
		fmt.Fprintf(&b, "  %s --> %s\n", mermaidID("gapic_"+p.Name), mermaidID("pb_"+p.Name))
	}
	fmt.Fprintf(&b, "  pb -- gRPC --> server[(%s server)]\n", g.cfg.Title)
	return b.String()
}

// resourceDiagram: every resource of the API under its parent, with the
// client field that manages it.
func (g *gen) resourceDiagram(v *sdkView) string {
	owner := map[string]string{}
	for _, s := range v.All {
		if s.Node.Resource != "" && owner[s.Node.Resource] == "" {
			owner[s.Node.Resource] = "client." + s.Access()
		}
	}
	var b strings.Builder
	b.WriteString("flowchart TD\n")
	rs := append([]*ir.Resource(nil), g.api.Resources...)
	sort.Slice(rs, func(i, j int) bool { return rs[i].Type < rs[j].Type })
	for _, r := range rs {
		label := ir.Pascal(r.Singular)
		if len(r.Patterns) > 0 {
			label += "<br/><code>" + r.Patterns[0] + "</code>"
		}
		if o := owner[r.Type]; o != "" {
			label += "<br/>" + o
		}
		fmt.Fprintf(&b, "  %s[\"%s\"]\n", mermaidID(r.Type), label)
	}
	for _, r := range rs {
		for _, p := range r.Parents {
			if g.api.Resource(p) != nil {
				fmt.Fprintf(&b, "  %s --> %s\n", mermaidID(p), mermaidID(r.Type))
			}
		}
	}
	return b.String()
}

// serviceDiagram: a service's facade type, its methods and nested services.
func (g *gen) serviceDiagram(s *svcView) string {
	var b strings.Builder
	b.WriteString("classDiagram\n")
	var node func(s *svcView)
	node = func(s *svcView) {
		fmt.Fprintf(&b, "  class %s {\n", s.Type)
		for _, m := range s.Methods {
			params := shortType(g, m.Params)
			res := "error"
			if m.Result != "" {
				res = shortType(g, m.Result)
			}
			fmt.Fprintf(&b, "    +%s(%s) %s\n", m.Name, params, res)
			if m.Paged {
				fmt.Fprintf(&b, "    +%sAutoPaging(%s) AutoPager\n", m.Name, params)
			}
		}
		if s.Modify != nil {
			fmt.Fprintf(&b, "    +Modify(name, edit) %s\n", shortType(g, s.Modify.Get.Result))
		}
		b.WriteString("  }\n")
		for _, c := range s.Children {
			node(c)
			fmt.Fprintf(&b, "  %s --> %s : %s\n", s.Type, c.Type, c.Field)
		}
		for _, n := range s.Nested {
			fmt.Fprintf(&b, "  %s ..> %s : %s\n", s.Type, n.Type, n.Field)
		}
	}
	node(s)
	return b.String()
}

func shortType(g *gen, full string) string {
	n, _ := g.goName(full)
	return n[strings.LastIndex(n, ".")+1:]
}
