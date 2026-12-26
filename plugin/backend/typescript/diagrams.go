// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

import (
	"strings"
)

// layersDiagram is the README's Mermaid diagram of the package's layers.
func (g *gen) layersDiagram(v *sdkView) string {
	var b strings.Builder
	b.WriteString("flowchart LR\n")
	b.WriteString("  app([Your code]) --> client[\"new " + v.Client + "()\"]\n")
	b.WriteString("  subgraph facade [\"" + v.Package + ": the SDK\"]\n    client\n")
	for _, s := range v.Visible {
		b.WriteString("    svc_" + s.Key + "[\"client." + s.Field + "<br/>" + s.Class + "\"]\n")
	}
	b.WriteString("  end\n  subgraph gapic [\"src/internal/gapic: GAPIC clients\"]\n")
	for _, p := range v.Gapics {
		b.WriteString("    gapic_" + p.Name + "[\"" + p.Name + "\"]\n")
	}
	b.WriteString("  end\n  gax[\"google-gax\"]\n")
	for _, s := range v.Visible {
		b.WriteString("  client --> svc_" + s.Key + "\n")
		if p := g.gapicFor(s.Node.Package); p != nil {
			b.WriteString("  svc_" + s.Key + " --> gapic_" + p.Name + "\n")
		}
	}
	b.WriteString("  gapic --> gax\n")
	b.WriteString("  gax -- \"gRPC (Node.js)\" --> server[(" + v.Title + " server)]\n")
	b.WriteString("  gax -- \"REST/JSON over fetch (browsers)\" --> gateway[(REST gateway)]\n")
	return b.String()
}

// resourceDiagram is the README's Mermaid diagram of the resource tree.
func (g *gen) resourceDiagram(v *sdkView) string {
	access := map[string]string{}
	for _, s := range v.All {
		if s.Node.Resource != "" && access[s.Node.Resource] == "" {
			access[s.Node.Resource] = "client." + s.Access
		}
	}
	if len(g.api.Resources) == 0 {
		return ""
	}
	id := func(t string) string {
		return strings.NewReplacer(".", "_", "/", "_", "-", "_").Replace(t)
	}
	var b strings.Builder
	b.WriteString("flowchart TD\n")
	for _, r := range g.api.Resources {
		label := r.Type[strings.LastIndex(r.Type, "/")+1:]
		if len(r.Patterns) > 0 {
			label += "<br/><code>" + r.Patterns[0] + "</code>"
		}
		if a := access[r.Type]; a != "" {
			label += "<br/>" + a
		}
		b.WriteString("  " + id(r.Type) + "[\"" + label + "\"]\n")
	}
	for _, r := range g.api.Resources {
		for _, p := range r.Parents {
			if g.api.Resource(p) != nil {
				b.WriteString("  " + id(p) + " --> " + id(r.Type) + "\n")
			}
		}
	}
	return b.String()
}
