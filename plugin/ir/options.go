// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package ir

// options.go reads the annotations of the descriptors that step 5 and 6 of the
// move to kiln's graph still read: google.api's are registered (genproto is
// linked in), so they are read as extensions.

import (
	"strings"

	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// messageResource is a message's google.api.resource. TEMPORARY: kiln's graph
// has no name_field, which resources.go reads from here.
func messageResource(md protoreflect.MessageDescriptor) *annotations.ResourceDescriptor {
	opts, ok := md.Options().(*descriptorpb.MessageOptions)
	if !ok || opts == nil {
		return nil
	}
	r, _ := proto.GetExtension(opts, annotations.E_Resource).(*annotations.ResourceDescriptor)
	if r == nil || r.GetType() == "" {
		return nil
	}
	return r
}

func defaultHost(sd protoreflect.ServiceDescriptor) string {
	opts, ok := sd.Options().(*descriptorpb.ServiceOptions)
	if !ok || opts == nil {
		return ""
	}
	h, _ := proto.GetExtension(opts, annotations.E_DefaultHost).(string)
	return h
}

// deprecated is a service's deprecated option.
func deprecated(sd protoreflect.ServiceDescriptor) bool {
	o, _ := sd.Options().(*descriptorpb.ServiceOptions)
	return o.GetDeprecated()
}

// comment is the leading comment of d, trimmed, with each line's single
// leading space removed.
func comment(d protoreflect.Descriptor) string {
	loc := d.ParentFile().SourceLocations().ByDescriptor(d)
	c := loc.LeadingComments
	if c == "" {
		return ""
	}
	lines := strings.Split(strings.TrimRight(c, "\n"), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(strings.TrimPrefix(l, " "), " \t")
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}
