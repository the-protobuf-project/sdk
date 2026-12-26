// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package golang

import (
	"strings"
)

// computeClients fills a package's client names by GAPIC's rule, when GAPIC
// is not run: the service name without a trailing version or "Service",
// and empty when that equals the package name (client.Client).
func (g *gen) computeClients(p *gapicPackage) {
	for _, s := range g.stubServices(p) {
		p.Clients[s] = reduceServName(s, p.Name) + "Client"
	}
}

func reduceServName(svc, pkg string) string {
	if i := strings.LastIndexByte(svc, 'V'); i >= 0 {
		ver := svc[i+1:] != ""
		for _, r := range svc[i+1:] {
			if r < '0' || r > '9' {
				ver = false
			}
		}
		if ver {
			svc = svc[:i]
		}
	}
	svc = strings.TrimSuffix(svc, "Service")
	if strings.EqualFold(svc, pkg) {
		return ""
	}
	return svc
}
