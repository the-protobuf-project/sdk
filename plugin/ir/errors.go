// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Error domains and reasons.

package ir

// ErrorDomain is an enum declared as error reasons with
// (service.v1.error_domain).
type ErrorDomain struct {
	// Domain is the google.rpc.ErrorInfo domain ("shop.acme.example").
	Domain string `json:"domain"`
	// Enum is the enum's full name; Package its proto package.
	Enum    string         `json:"enum"`
	Package string         `json:"package"`
	Reasons []*ErrorReason `json:"reasons"`
}

// ErrorReason is one reason (service.v1.error_reason).
type ErrorReason struct {
	// Reason is the ErrorInfo reason as sent: the value name without the
	// enum's prefix ("HOLD_NOT_ACTIVE").
	Reason string `json:"reason"`
	// Name is the sentinel's PascalCase stem ("HoldNotActive"); backends
	// prefix it (Go: ErrHoldNotActive).
	Name string `json:"name"`
	// Code is the google.rpc.Code name ("FAILED_PRECONDITION").
	Code        string `json:"code"`
	Description string `json:"description,omitempty"`
	Fix         string `json:"fix,omitempty"`
	// Detail is the detail kind the reason's errors carry: "BadRequest",
	// "ResourceInfo", "PreconditionFailure" or empty.
	Detail    string `json:"detail,omitempty"`
	Retryable bool   `json:"retryable,omitempty"`
	// Packages that declare this reason in this domain (a reason shared by
	// several packages' enums is one reason).
	Packages []string `json:"packages"`
}
