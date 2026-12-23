// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"fmt"
	"sort"
	"strings"
)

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
