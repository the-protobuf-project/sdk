// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

import (
	"sort"
)

// grpcCodes are the gRPC status codes, with their error classes.
var grpcCodes = []codeView{
	{0, "OK", "", 200, ""},
	{1, "CANCELLED", "CancelledError", 499, "The call was cancelled, typically by the caller (an aborted signal)."},
	{2, "UNKNOWN", "UnknownError", 500, "An unknown error."},
	{3, "INVALID_ARGUMENT", "InvalidArgumentError", 400, "The request is invalid; violations names the fields."},
	{4, "DEADLINE_EXCEEDED", "DeadlineExceededError", 504, "The call did not finish within its timeout."},
	{5, "NOT_FOUND", "NotFoundError", 404, "The resource does not exist."},
	{6, "ALREADY_EXISTS", "AlreadyExistsError", 409, "The resource already exists."},
	{7, "PERMISSION_DENIED", "PermissionDeniedError", 403, "The caller may not do this."},
	{8, "RESOURCE_EXHAUSTED", "ResourceExhaustedError", 429, "A quota or limit is exhausted."},
	{9, "FAILED_PRECONDITION", "FailedPreconditionError", 400, "The system is not in the state the call needs."},
	{10, "ABORTED", "AbortedError", 409, "The call was aborted, typically by a concurrency conflict (an etag mismatch); retry the read-modify-write."},
	{11, "OUT_OF_RANGE", "OutOfRangeError", 400, "A value is out of range."},
	{12, "UNIMPLEMENTED", "UnimplementedError", 501, "The server does not implement the method."},
	{13, "INTERNAL", "InternalError", 500, "An internal server error."},
	{14, "UNAVAILABLE", "UnavailableError", 503, "The service is unavailable; the client retries these."},
	{15, "DATA_LOSS", "DataLossError", 500, "Unrecoverable data loss."},
	{16, "UNAUTHENTICATED", "UnauthenticatedError", 401, "The call has no valid credentials."},
}

func codeClass(name string) string {
	for _, c := range grpcCodes {
		if c.Name == name {
			return c.Class
		}
	}
	return "UnknownError"
}

func (g *gen) reasonsView(v *sdkView) {
	if !g.cfg.Errors.SentinelsEnabled() {
		return
	}
	allowed := map[string]bool{}
	for _, d := range g.cfg.Errors.Domains {
		allowed[d] = true
	}
	byName := map[string]*reasonView{}
	for _, d := range g.api.Errors {
		if len(allowed) > 0 && !allowed[d.Domain] {
			continue
		}
		for _, r := range d.Reasons {
			if rv := byName[r.Name]; rv != nil {
				if !contains(rv.Domains, d.Domain) {
					rv.Domains = append(rv.Domains, d.Domain)
				}
				continue
			}
			rv := &reasonView{
				Name: r.Name, Reason: r.Reason, Domain: d.Domain, Domains: []string{d.Domain}, Code: r.Code, Class: codeClass(r.Code),
				Description: r.Description, Fix: r.Fix, Detail: r.Detail, Retryable: r.Retryable, Guard: "is" + r.Name,
			}
			byName[r.Name] = rv
			v.Reasons = append(v.Reasons, *rv)
		}
	}
	// Domains collected after the first copy was appended.
	for i := range v.Reasons {
		v.Reasons[i].Domains = byName[v.Reasons[i].Name].Domains
		sort.Strings(v.Reasons[i].Domains)
	}
	if len(v.Reasons) > 0 {
		v.Reason = &v.Reasons[0]
	}
}
