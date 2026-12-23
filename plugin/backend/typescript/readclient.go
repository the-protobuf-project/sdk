// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/ir"
)

var (
	classRE    = regexp.MustCompile(`(?m)^export class (\w+) \{`)
	settingsRE = regexp.MustCompile(`constructSettings\(\s*'([\w.]+)'`)
	stubListRE = regexp.MustCompile(`(?s)const \w+StubMethods = \[(.*?)\];`)
	quotedRE   = regexp.MustCompile(`'(\w+)'`)
	pageRE     = regexp.MustCompile(`(\w+): new this\._gaxModule\.PageDescriptor\(`)
)

// readClient reads back what GAPIC wrote for a service: the client class,
// the inner call of every RPC, and the RPCs it pages. It fails if the
// output no longer has the shape the facade relies on.
func readClient(s *ir.Service, src string) (*gapicClient, error) {
	m := classRE.FindStringSubmatch(src)
	if m == nil {
		return nil, fmt.Errorf("sdk: typescript: found no exported client class in GAPIC's client for %s", s.Proto)
	}
	if sm := settingsRE.FindStringSubmatch(src); sm == nil || sm[1] != s.Proto {
		return nil, fmt.Errorf("sdk: typescript: GAPIC's client %s does not construct settings for %s", m[1], s.Proto)
	}
	c := &gapicClient{Class: m[1], Calls: map[string]string{}, Paged: map[string]bool{}}
	sl := stubListRE.FindStringSubmatch(src)
	if sl == nil {
		return nil, fmt.Errorf("sdk: typescript: found no stub method list in GAPIC's client %s", c.Class)
	}
	calls := map[string]string{}
	for _, q := range quotedRE.FindAllStringSubmatch(sl[1], -1) {
		calls[strings.ToLower(q[1])] = q[1]
	}
	paged := map[string]bool{}
	for _, pm := range pageRE.FindAllStringSubmatch(src, -1) {
		paged[pm[1]] = true
	}
	var walk func(*ir.Service) error
	walk = func(n *ir.Service) error {
		for _, meth := range n.Methods {
			call, ok := calls[strings.ToLower(meth.RPC)]
			if !ok {
				return fmt.Errorf("sdk: typescript: GAPIC's client %s has no inner call for %s", c.Class, meth.FullName)
			}
			c.Calls[meth.RPC] = call
			if paged[call] {
				c.Paged[meth.RPC] = true
			}
		}
		for _, ch := range n.Children {
			if err := walk(ch); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(s); err != nil {
		return nil, err
	}
	return c, nil
}
