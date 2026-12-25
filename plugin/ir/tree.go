// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package ir

// tree.go builds one service's tree: its methods, placed under the resources
// they are about, from the resources' parents.

import (
	"fmt"
	"sort"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/sdk/plugin/config"
)

// methodPlan is one method before placement in the tree.
type methodPlan struct {
	method   *Method
	resource string
}

func (b *builder) service(gs *irv1.Service, sc config.Service) (*Service, error) {
	var plans []*methodPlan
	for i := range gs.Methods {
		gm := &gs.Methods[i]
		mc := b.cfg.Methods[gm.Name]
		if mc.Exclude {
			continue
		}
		m, err := b.method(gm)
		if err != nil {
			return nil, err
		}
		if mc.Name != "" {
			m.Name = mc.Name
		}
		plans = append(plans, &methodPlan{method: m, resource: m.Resource})
	}
	inService := map[string]bool{}
	for _, p := range plans {
		if p.resource != "" {
			inService[p.resource] = true
		}
	}
	parentIn := func(t string) string {
		for _, p := range b.resources[t].Parents {
			if inService[p] {
				return p
			}
		}
		return ""
	}
	root := b.rootNode(gs, sc, b.primary(gs, inService, parentIn))
	b.place(root, plans, parentIn)
	return root, checkVerbs(root)
}

// primary is the resource a service is about: its only top-level resource,
// or, of several, the one the service is named after.
func (b *builder) primary(gs *irv1.Service, inService map[string]bool, parentIn func(string) string) string {
	var tops []string
	for t := range inService {
		if parentIn(t) == "" {
			tops = append(tops, t)
		}
	}
	sort.Strings(tops)
	switch {
	case len(tops) == 1:
		return tops[0]
	case len(tops) > 1:
		primary := ""
		stem := strings.TrimSuffix(lastName(gs.Name), "Service")
		for _, t := range tops {
			r := b.resources[t]
			if Pascal(r.Singular) == stem || Pascal(r.Plural) == stem {
				primary = t
			}
		}
		return primary
	}
	return ""
}

// rootNode is the service's own node, from kiln's service and sdk.yaml's.
func (b *builder) rootNode(gs *irv1.Service, sc config.Service, primary string) *Service {
	f := b.k.serviceFile(gs)
	root := &Service{
		Proto: gs.Name, ProtoName: lastName(gs.Name), Package: f.Package,
		File: f.Name, DefaultHost: gs.DefaultHost, Resource: primary,
		Doc: gs.Comment, Deprecated: isDeprecated(&gs.Node), Hidden: sc.Hidden,
	}
	if sc.Doc != "" {
		root.Doc = sc.Doc
	}
	root.Name = sc.Name
	if root.Name == "" {
		if primary != "" {
			root.Name = Pascal(b.resources[primary].Plural)
		} else {
			root.Name = Pascal(strings.TrimSuffix(root.ProtoName, "Service"))
		}
	}
	root.Key = sc.Key
	if root.Key == "" {
		root.Key = Snake(root.Name)
	}
	root.TypeName = sc.Type
	if root.TypeName == "" {
		root.TypeName = b.singularName(root.Name, primary) + "Service"
	}
	root.Path = []string{root.Name}
	return root
}

// place puts each method on the node of its resource, making the nodes of
// the resources below the root as they are needed.
func (b *builder) place(root *Service, plans []*methodPlan, parentIn func(string) string) {
	nodes := map[string]*Service{}
	if root.Resource != "" {
		nodes[root.Resource] = root
	}
	var node func(t string) *Service
	node = func(t string) *Service {
		if n, ok := nodes[t]; ok {
			return n
		}
		parent := root
		if p := parentIn(t); p != "" {
			parent = node(p)
		}
		r := b.resources[t]
		n := &Service{
			Name: Pascal(r.Plural), Key: root.Key, Proto: root.Proto, ProtoName: root.ProtoName,
			Package: root.Package, File: root.File, DefaultHost: root.DefaultHost, Resource: t,
		}
		n.TypeName = strings.TrimSuffix(parent.TypeName, "Service") + Pascal(r.Singular) + "Service"
		n.Path = append(append([]string(nil), parent.Path...), n.Name)
		parent.Children = append(parent.Children, n)
		nodes[t] = n
		return n
	}
	for _, p := range plans {
		target := root
		if p.resource != "" {
			target = node(p.resource)
		}
		target.Methods = append(target.Methods, p.method)
	}
}

// checkVerbs refuses two methods of one node that share a verb.
func checkVerbs(s *Service) error {
	seen := map[string]string{}
	for _, m := range s.Methods {
		if other, ok := seen[m.Name]; ok {
			return fmt.Errorf("sdk: %s and %s both become %s.%s; rename one in sdk.yaml:\n  methods:\n    %s: {name: <Verb>}",
				other, m.FullName, strings.Join(s.Path, "."), m.Name, m.FullName)
		}
		seen[m.Name] = m.FullName
		if m.Pagination != nil {
			seen[m.Name+"AutoPaging"] = m.FullName
		}
	}
	for _, c := range s.Children {
		if err := checkVerbs(c); err != nil {
			return err
		}
	}
	return nil
}

// singularName is a field name's singular: the resource's singular when the
// name is the resource's plural, else Singular.
func (b *builder) singularName(name, resource string) string {
	if resource != "" {
		r := b.resources[resource]
		if Pascal(r.Plural) == name {
			return Pascal(r.Singular)
		}
	}
	return Singular(name)
}
