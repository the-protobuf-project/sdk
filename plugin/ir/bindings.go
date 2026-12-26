// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package ir

// bindings.go is the SDK's refusal of bad google.api.http rules. kiln only
// warns about them (lint); the SDK refuses, with the texts it has always
// given. The path templates are read by kiln's httprule package, the rest are
// the SDK's own rules on kiln's graph: the rule's pattern, its path, streaming,
// and what path variables, body and response_body name in the messages.
//
// The SDK keeps these refusals and their texts: the old behaviour is the spec.
// kiln's own check is requested in
// https://github.com/the-protobuf-project/kiln/issues/116; nothing changes when
// kiln ships it unless the maintainer says so (this is not TEMPORARY).

import (
	"fmt"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/httprule"
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
)

// checkBindings refuses a bad HTTP rule of any method of the files that hold
// the selected services, then routes that cannot be told apart.
func (b *builder) checkBindings() error {
	k, err := b.kiln()
	if err != nil {
		return err
	}
	selected := map[string]bool{}
	for _, p := range b.serviceFiles() {
		selected[p] = true
	}
	var routes []*httprule.Route
	for i := range k.ir.Files {
		f := &k.ir.Files[i]
		if !selected[f.Name] {
			continue
		}
		for _, s := range f.Services {
			for j := range s.Methods {
				rs, err := checkMethodRules(k, &s.Methods[j])
				if err != nil {
					return fmt.Errorf("sdk: %s: %w", s.Methods[j].Name, err)
				}
				routes = append(routes, rs...)
			}
		}
	}
	if c := httprule.Conflicts(routes); len(c) > 0 {
		return fmt.Errorf("sdk: %w", c[0])
	}
	return nil
}

// checkMethodRules checks the rules of one method and returns their routes.
func checkMethodRules(k *kiln, m *irv1.Method) ([]*httprule.Route, error) {
	if len(m.HTTP) == 0 {
		return nil, nil
	}
	if m.ClientStreaming {
		return nil, fmt.Errorf("client streaming cannot be transcoded; remove the google.api.http rule or the stream keyword")
	}
	for i, r := range m.HTTP {
		// kiln keeps a rule with no pattern as an empty verb and path. A custom
		// pattern with a path but no kind passes, as it always has.
		var err error
		switch {
		case r.Verb == "" && r.Path == "":
			err = fmt.Errorf("the rule declares no pattern (get, post, put, patch, delete, or custom)")
		case r.Path == "":
			err = fmt.Errorf("the %s pattern has an empty path", r.Verb)
		}
		if err != nil && i > 0 {
			err = fmt.Errorf("additional_bindings[%d]: %w", i-1, err)
		}
		if err != nil {
			return nil, err
		}
	}
	var routes []*httprule.Route
	for i, r := range m.HTTP {
		route, err := checkRule(k, m, r, fmt.Sprintf("%s binding %d", m.Name, i))
		if err != nil {
			return nil, fmt.Errorf("binding %d (%s %s): %w", i, r.Verb, r.Path, err)
		}
		routes = append(routes, route)
	}
	return routes, nil
}

// checkRule parses and compiles the template of one rule and checks what it
// binds against the request and response messages.
func checkRule(k *kiln, m *irv1.Method, r irv1.HTTPRule, source string) (*httprule.Route, error) {
	tmpl, err := httprule.Parse(r.Path)
	if err != nil {
		return nil, err
	}
	route, err := httprule.Compile(tmpl)
	if err != nil {
		return nil, err
	}
	route.HTTPMethod, route.Source = r.Verb, source
	in, out := k.msgs[m.Input], k.msgs[m.Output]
	for _, v := range r.Variables {
		if err := checkPathVariable(k, in, v.Field); err != nil {
			return nil, err
		}
	}
	if r.Body != "" && r.Body != "*" {
		if err := checkBody(in, r.Body); err != nil {
			return nil, err
		}
	}
	if r.ResponseBody != "" {
		if err := checkTopLevel("response_body", r.ResponseBody); err != nil {
			return nil, err
		}
		if _, err := resolveField(k, out, []string{r.ResponseBody}); err != nil {
			return nil, fmt.Errorf("response_body %q: %w", r.ResponseBody, err)
		}
	}
	return route, nil
}

// checkPathVariable checks that a variable binds a singular field that a path
// segment can be parsed into.
func checkPathVariable(k *kiln, in *irv1.Message, path string) error {
	f, err := resolveField(k, in, strings.Split(path, "."))
	if err != nil {
		return fmt.Errorf("path variable %q: %w", path, err)
	}
	name := lastName(f.Name)
	if !pathBindable(f) {
		return fmt.Errorf("path variable %q binds field %q of type %s, which cannot be parsed from a path segment", path, name, typeName(f))
	}
	if f.Cardinality == "repeated" {
		return fmt.Errorf("path variable %q binds repeated field %q; a path variable must bind a non-repeated field", path, name)
	}
	return nil
}

// checkBody checks that body names a top-level singular message field.
func checkBody(in *irv1.Message, body string) error {
	if err := checkTopLevel("body", body); err != nil {
		return err
	}
	f := fieldNamed(in, body)
	if f == nil {
		return fmt.Errorf("body %q: message %s has no field %q", body, in.Name, body)
	}
	if f.Cardinality == "repeated" {
		return fmt.Errorf("body %q names a repeated field, which cannot receive a request body", body)
	}
	if typeName(f) != "message" {
		return fmt.Errorf("body %q names a field of type %s; a body field must be a message", body, typeName(f))
	}
	return nil
}

// checkTopLevel refuses a dotted body or response_body.
func checkTopLevel(option, value string) error {
	if strings.Contains(value, ".") {
		return fmt.Errorf("%s %q names a nested field; %s must name a top-level field of the message, or %q", option, value, option, "*")
	}
	return nil
}
