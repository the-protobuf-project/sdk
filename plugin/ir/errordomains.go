// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package ir

// errors.go reads the error domains and reasons from kiln's graph. kiln
// carries a third-party option as its name, number and the wire bytes of its
// value; service.v1's (error_domain, error_reason) are read by field number
// from those bytes, so the plugin needs no dependency on protoc-gen-service
// and works whether or not anything registered them.

import (
	"fmt"
	"sort"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
)

// Extension numbers of service.v1 (buf.build/the-protobuf-project/service).
const (
	extErrorDomain = 53004 // EnumOptions: ErrorDomainOptions
	extErrorReason = 53005 // EnumValueOptions: ErrorReasonOptions
)

// collectErrors reads the error domains of every package a selected service
// or an API type lives in.
func (b *builder) collectErrors() error {
	k, err := b.kiln()
	if err != nil {
		return err
	}
	pkgs := map[string]bool{}
	for _, sd := range b.services {
		pkgs[string(sd.ParentFile().Package())] = true
	}
	for _, f := range b.api.Files {
		pkgs[f.Package] = true
	}
	allowed := map[string]bool{}
	for _, d := range b.cfg.Errors.Domains {
		allowed[d] = true
	}
	reasons := map[reasonKey]*ErrorReason{}
	for _, p := range b.order {
		f := k.files[p]
		if f == nil || !pkgs[f.Package] {
			continue
		}
		walkEnums(f, func(e *irv1.Enum) {
			if err != nil {
				return
			}
			var d *ErrorDomain
			if d, err = b.errorDomain(f, e, allowed, reasons); d != nil {
				b.api.Errors = append(b.api.Errors, d)
			}
		})
		if err != nil {
			return err
		}
	}
	return b.checkSentinels(reasons)
}

type reasonKey struct{ domain, reason string }

// errorDomain is the domain an enum declares, or nil when it declares none or
// sdk.yaml leaves it out.
func (b *builder) errorDomain(f *irv1.File, e *irv1.Enum, allowed map[string]bool, reasons map[reasonKey]*ErrorReason) (*ErrorDomain, error) {
	opt, ok := wireOption(e.Options, extErrorDomain)
	if !ok {
		return nil, nil
	}
	strs, _ := wireFields(opt)
	domain := strs[1]
	if domain == "" {
		return nil, fmt.Errorf("sdk: %s: (service.v1.error_domain) has no domain", e.Name)
	}
	if len(allowed) > 0 && !allowed[domain] {
		return nil, nil
	}
	d := &ErrorDomain{Domain: domain, Enum: e.Name, Package: f.Package}
	prefix := ScreamingSnake(lastName(e.Name)) + "_"
	for i := range e.Values {
		v := &e.Values[i]
		if v.Number == 0 {
			continue
		}
		raw, ok := wireOption(v.Options, extErrorReason)
		if !ok {
			return nil, fmt.Errorf("sdk: %s: every reason of an error_domain enum needs (service.v1.error_reason) with a code", v.Name)
		}
		strs, ints := wireFields(raw)
		code := strs[1]
		if !rpcCodes[code] {
			return nil, fmt.Errorf("sdk: %s: code %q is not a google.rpc.Code name", v.Name, code)
		}
		reason := strings.TrimPrefix(lastName(v.Name), prefix)
		key := reasonKey{domain, reason}
		if r, ok := reasons[key]; ok {
			if r.Code != code {
				return nil, fmt.Errorf("sdk: reason %s of domain %s has code %s in %s and %s in %s", reason, domain, r.Code, r.Packages[0], code, f.Package)
			}
			r.Packages = appendUnique(r.Packages, f.Package)
			d.Reasons = append(d.Reasons, r)
			continue
		}
		name := Pascal(strings.ToLower(reason))
		if n, ok := b.cfg.Errors.Rename[domain+"/"+reason]; ok {
			name = n // this domain's reason only
		} else if n, ok := b.cfg.Errors.Rename[reason]; ok {
			name = n
		}
		r := &ErrorReason{
			Reason: reason, Name: name, Code: code, Description: strs[2], Fix: strs[3],
			Detail: detailKinds[ints[4]], Retryable: ints[5] != 0, Packages: []string{f.Package},
		}
		reasons[key] = r
		d.Reasons = append(d.Reasons, r)
	}
	return d, nil
}

// checkSentinels allows one sentinel name per (domain, reason).
func (b *builder) checkSentinels(reasons map[reasonKey]*ErrorReason) error {
	names := map[string]reasonKey{}
	var ks []reasonKey
	for k := range reasons {
		ks = append(ks, k)
	}
	sort.Slice(ks, func(i, j int) bool {
		if ks[i].domain != ks[j].domain {
			return ks[i].domain < ks[j].domain
		}
		return ks[i].reason < ks[j].reason
	})
	for _, k := range ks {
		r := reasons[k]
		if other, ok := names[r.Name]; ok {
			return fmt.Errorf("sdk: error reasons %s (%s) and %s (%s) both become sentinel %s; rename one, by domain/reason:\n  errors:\n    rename:\n      %s/%s: <Name>",
				other.reason, other.domain, k.reason, k.domain, r.Name, k.domain, k.reason)
		}
		names[r.Name] = k
	}
	return nil
}
