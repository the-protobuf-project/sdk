// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package ir

// methods.go builds a Method from kiln: the graph gives the signature,
// streaming, HTTP bindings and signatures; the facts aip.method_class,
// aip.custom_verb, aip.resource and aip.pagination give the rest. The SDK's
// own rules (which custom methods bind to a resource, the paging it accepts
// beyond AIP's) stay here as code on top of those values.

import (
	"fmt"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/factsv1"
	"github.com/the-protobuf-project/kiln/abi/go/httprule"
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
)

// methodFacts are kiln's facts of one method.
type methodFacts struct {
	class, verb string
	resource    string
	paging      *pagingFact
}

// standard maps kiln's aip.method_class to the SDK's kind and verb.
var standard = map[string]struct {
	kind Kind
	sdk  string
}{
	"create":       {KindCreate, "New"},
	"get":          {KindGet, "Get"},
	"update":       {KindUpdate, "Update"},
	"delete":       {KindDelete, "Delete"},
	"undelete":     {KindUndelete, "Undelete"},
	"list":         {KindList, "List"},
	"batch_get":    {KindBatchGet, "BatchGet"},
	"batch_create": {KindBatchCreate, "BatchNew"},
	"batch_update": {KindBatchUpdate, "BatchUpdate"},
	"batch_delete": {KindBatchDelete, "BatchDelete"},
}

func (b *builder) methodFacts(k *kiln, gm *irv1.Method) (f methodFacts, err error) {
	name, file := gm.Name, k.fileOf[gm.Name]
	ok, err := k.fact("method", name, file, "aip.method_class", &f.class)
	if err != nil || !ok {
		return f, errOr(err, fmt.Errorf("sdk: kiln has no aip.method_class for %s", name))
	}
	var res *factsv1.Name
	for key, v := range map[string]any{"aip.custom_verb": &f.verb, "aip.resource": &res, "aip.pagination": &f.paging} {
		if _, err := k.fact("method", name, file, key, v); err != nil {
			return f, err
		}
	}
	if res != nil {
		f.resource = res.Name
	}
	return f, nil
}

func errOr(a, b error) error {
	if a != nil {
		return a
	}
	return b
}

// method builds one RPC from kiln's graph and facts.
func (b *builder) method(gm *irv1.Method) (*Method, error) {
	k, err := b.kiln()
	if err != nil {
		return nil, err
	}
	f, err := b.methodFacts(k, gm)
	if err != nil {
		return nil, err
	}
	svc, rpc := splitName(gm.Name)
	m := &Method{
		RPC: rpc, FullName: gm.Name, GRPCPath: fmt.Sprintf("/%s/%s", svc, rpc),
		Input: gm.Input, OutputType: gm.Output,
		Doc: gm.Comment, Deprecated: isDeprecated(&gm.Node),
	}
	for i, r := range gm.HTTP {
		h := &HTTPRule{Method: r.Verb, Path: r.Path, Body: r.Body}
		// A rule's custom verb is what its own template spells.
		tmpl, err := httprule.Parse(r.Path)
		if err != nil {
			return nil, fmt.Errorf("sdk: %s: %w", gm.Name, err)
		}
		h.Verb = tmpl.Verb
		for _, v := range r.Variables {
			h.PathParams = append(h.PathParams, v.Field)
		}
		if i == 0 {
			m.HTTP = h
		} else {
			m.AdditionalHTTP = append(m.AdditionalHTTP, h)
		}
	}
	for _, s := range gm.Signatures {
		if len(s) > 0 {
			m.Signatures = append(m.Signatures, s)
		}
	}
	if m.OutputType != "google.protobuf.Empty" {
		m.Output = m.OutputType
	}
	switch {
	case gm.ClientStreaming && gm.ServerStreaming:
		m.Streaming = BidiStreaming
	case gm.ClientStreaming:
		m.Streaming = ClientStreaming
	case gm.ServerStreaming:
		m.Streaming = ServerStreaming
	}
	m.LRO = m.OutputType == "google.longrunning.Operation"
	b.classify(m, f, k.msgs[gm.Input])
	b.fieldRoles(m, k.msgs[gm.Input])
	m.Pagination = b.pagination(k, gm, f.paging)
	return m, nil
}

// splitName is a method's service full name and its own name.
func splitName(full string) (svc, rpc string) {
	i := strings.LastIndexByte(full, '.')
	return full[:i], full[i+1:]
}

// classify sets the kind, the SDK's name and the resource of a method.
func (b *builder) classify(m *Method, f methodFacts, in *irv1.Message) {
	if v, ok := standard[f.class]; ok && b.resources[f.resource] != nil {
		m.Kind, m.Name, m.Resource = v.kind, v.sdk, f.resource
		return
	}
	// A List method whose paging is not AIP's is custom for kiln.
	if rest, ok := strings.CutPrefix(m.RPC, "List"); ok && rest != "" && f.class == "custom" && f.verb == "list" && f.resource == "" {
		if t := b.resourceNamed(rest, true); t != "" {
			m.Kind, m.Name, m.Resource = KindList, "List", t
			return
		}
	}
	// The SDK binds a custom method to a resource only by the request's
	// name or parent reference.
	bound := b.referenced(in, "name", false)
	if bound == "" {
		bound = b.referenced(in, "parent", true)
	}
	if bound == "" {
		m.Kind, m.Name = KindService, m.RPC
		return
	}
	m.Kind, m.Resource = KindCustom, bound
	if m.HTTP != nil {
		m.Verb = m.HTTP.Verb // as the binding spells it: kiln's verb also takes a trailing segment
	}
	if b.resources[f.resource] != nil {
		m.Resource = f.resource
	}
	r := b.resources[m.Resource]
	pn := b.protoNames[m.Resource]
	if m.Verb != "" {
		m.Name = Pascal(m.Verb)
	} else {
		m.Name = stripWord(m.RPC, Pascal(r.Singular), Pascal(r.Plural), Pascal(pn[0]), Pascal(pn[1]))
	}
	if m.Name == "" {
		m.Name = m.RPC
	}
}
