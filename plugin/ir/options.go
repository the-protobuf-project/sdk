// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package ir

// options.go reads the annotations the IR is built from. google.api's are
// registered (genproto is linked in), so they are read as extensions.
// service.v1's (error_domain, error_reason) are read by field number from
// the options' wire bytes, so the plugin needs no dependency on
// protoc-gen-service and works whether or not anything registered them.

import (
	"strings"

	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// Extension numbers of service.v1 (buf.build/the-protobuf-project/service).
const (
	extErrorDomain = 53004 // EnumOptions: ErrorDomainOptions
	extErrorReason = 53005 // EnumValueOptions: ErrorReasonOptions
)

func fieldBehaviors(fd protoreflect.FieldDescriptor) []string {
	opts, ok := fd.Options().(*descriptorpb.FieldOptions)
	if !ok || opts == nil {
		return nil
	}
	bs, _ := proto.GetExtension(opts, annotations.E_FieldBehavior).([]annotations.FieldBehavior)
	out := make([]string, 0, len(bs))
	for _, b := range bs {
		out = append(out, b.String())
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func resourceReference(fd protoreflect.FieldDescriptor) *Reference {
	opts, ok := fd.Options().(*descriptorpb.FieldOptions)
	if !ok || opts == nil {
		return nil
	}
	r, _ := proto.GetExtension(opts, annotations.E_ResourceReference).(*annotations.ResourceReference)
	if r == nil || (r.GetType() == "" && r.GetChildType() == "") {
		return nil
	}
	return &Reference{Type: r.GetType(), ChildType: r.GetChildType()}
}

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

func fileResources(fd protoreflect.FileDescriptor) []*annotations.ResourceDescriptor {
	opts, ok := fd.Options().(*descriptorpb.FileOptions)
	if !ok || opts == nil {
		return nil
	}
	rs, _ := proto.GetExtension(opts, annotations.E_ResourceDefinition).([]*annotations.ResourceDescriptor)
	return rs
}

func defaultHost(sd protoreflect.ServiceDescriptor) string {
	opts, ok := sd.Options().(*descriptorpb.ServiceOptions)
	if !ok || opts == nil {
		return ""
	}
	h, _ := proto.GetExtension(opts, annotations.E_DefaultHost).(string)
	return h
}

func deprecated(d protoreflect.Descriptor) bool {
	switch o := d.Options().(type) {
	case *descriptorpb.MessageOptions:
		return o.GetDeprecated()
	case *descriptorpb.FieldOptions:
		return o.GetDeprecated()
	case *descriptorpb.EnumOptions:
		return o.GetDeprecated()
	case *descriptorpb.EnumValueOptions:
		return o.GetDeprecated()
	case *descriptorpb.ServiceOptions:
		return o.GetDeprecated()
	case *descriptorpb.MethodOptions:
		return o.GetDeprecated()
	}
	return false
}

// rawExtension returns the bytes of the length-delimited extension num in
// opts, wherever it is held: as a known extension or as unknown fields.
func rawExtension(opts proto.Message, num protowire.Number) ([]byte, bool) {
	if opts == nil {
		return nil, false
	}
	b, err := proto.MarshalOptions{Deterministic: true}.Marshal(opts)
	if err != nil {
		return nil, false
	}
	var out []byte
	found := false
	for len(b) > 0 {
		n, typ, l := protowire.ConsumeTag(b)
		if l < 0 {
			return nil, false
		}
		b = b[l:]
		if n == num && typ == protowire.BytesType {
			v, l := protowire.ConsumeBytes(b)
			if l < 0 {
				return nil, false
			}
			// Repeated occurrences of a message field merge.
			out = append(out, v...)
			found = true
			b = b[l:]
			continue
		}
		l = protowire.ConsumeFieldValue(n, typ, b)
		if l < 0 {
			return nil, false
		}
		b = b[l:]
	}
	return out, found
}

// wireFields decodes a flat message of string, varint and bool fields into
// strings and integers by number.
func wireFields(b []byte) (map[protowire.Number]string, map[protowire.Number]uint64) {
	strs, ints := map[protowire.Number]string{}, map[protowire.Number]uint64{}
	for len(b) > 0 {
		n, typ, l := protowire.ConsumeTag(b)
		if l < 0 {
			return strs, ints
		}
		b = b[l:]
		switch typ {
		case protowire.BytesType:
			v, l := protowire.ConsumeBytes(b)
			if l < 0 {
				return strs, ints
			}
			strs[n] = string(v)
			b = b[l:]
		case protowire.VarintType:
			v, l := protowire.ConsumeVarint(b)
			if l < 0 {
				return strs, ints
			}
			ints[n] = v
			b = b[l:]
		default:
			l = protowire.ConsumeFieldValue(n, typ, b)
			if l < 0 {
				return strs, ints
			}
			b = b[l:]
		}
	}
	return strs, ints
}

// errorDomain reads (service.v1.error_domain).domain of an enum.
func errorDomain(ed protoreflect.EnumDescriptor) (string, bool) {
	opts, _ := ed.Options().(*descriptorpb.EnumOptions)
	if opts == nil {
		return "", false
	}
	b, ok := rawExtension(opts, extErrorDomain)
	if !ok {
		return "", false
	}
	strs, _ := wireFields(b)
	return strs[1], true
}

// reasonOptions is (service.v1.error_reason).
type reasonOptions struct {
	Code, Description, Fix string
	Detail                 uint64
	Retryable, Sentinel    bool
}

func errorReason(vd protoreflect.EnumValueDescriptor) (reasonOptions, bool) {
	opts, _ := vd.Options().(*descriptorpb.EnumValueOptions)
	if opts == nil {
		return reasonOptions{}, false
	}
	b, ok := rawExtension(opts, extErrorReason)
	if !ok {
		return reasonOptions{}, false
	}
	strs, ints := wireFields(b)
	return reasonOptions{
		Code: strs[1], Description: strs[2], Fix: strs[3],
		Detail: ints[4], Retryable: ints[5] != 0, Sentinel: ints[6] != 0,
	}, true
}

var detailKinds = map[uint64]string{1: "BadRequest", 2: "ResourceInfo", 3: "PreconditionFailure"}

// rpcCodes are the google.rpc.Code names an error reason may use.
var rpcCodes = map[string]bool{
	"CANCELLED": true, "UNKNOWN": true, "INVALID_ARGUMENT": true, "DEADLINE_EXCEEDED": true,
	"NOT_FOUND": true, "ALREADY_EXISTS": true, "PERMISSION_DENIED": true, "RESOURCE_EXHAUSTED": true,
	"FAILED_PRECONDITION": true, "ABORTED": true, "OUT_OF_RANGE": true, "UNIMPLEMENTED": true,
	"INTERNAL": true, "UNAVAILABLE": true, "DATA_LOSS": true, "UNAUTHENTICATED": true,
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
