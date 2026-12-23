// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

import (
	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

func defaultHost(sd protoreflect.ServiceDescriptor) string {
	opts, ok := sd.Options().(*descriptorpb.ServiceOptions)
	if !ok || opts == nil {
		return ""
	}
	h, _ := proto.GetExtension(opts, annotations.E_DefaultHost).(string)
	return h
}

func httpRule(md protoreflect.MethodDescriptor) *annotations.HttpRule {
	opts, ok := md.Options().(*descriptorpb.MethodOptions)
	if !ok || opts == nil {
		return nil
	}
	r, _ := proto.GetExtension(opts, annotations.E_Http).(*annotations.HttpRule)
	if r == nil || r.GetPattern() == nil {
		return nil
	}
	return r
}

// httpRuleObj is an HttpRule as protobuf.js parses the option.
func httpRuleObj(r *annotations.HttpRule) *jsonObj {
	o := newObj()
	switch p := r.GetPattern().(type) {
	case *annotations.HttpRule_Get:
		o.set("get", p.Get)
	case *annotations.HttpRule_Put:
		o.set("put", p.Put)
	case *annotations.HttpRule_Post:
		o.set("post", p.Post)
	case *annotations.HttpRule_Delete:
		o.set("delete", p.Delete)
	case *annotations.HttpRule_Patch:
		o.set("patch", p.Patch)
	case *annotations.HttpRule_Custom:
		o.set("custom", newObj().set("kind", p.Custom.GetKind()).set("path", p.Custom.GetPath()))
	}
	if r.GetBody() != "" {
		o.set("body", r.GetBody())
	}
	if r.GetResponseBody() != "" {
		o.set("response_body", r.GetResponseBody())
	}
	if len(r.GetAdditionalBindings()) > 0 {
		var ab []any
		for _, b := range r.GetAdditionalBindings() {
			ab = append(ab, httpRuleObj(b))
		}
		o.set("additional_bindings", ab)
	}
	return o
}
