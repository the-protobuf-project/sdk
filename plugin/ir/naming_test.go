// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package ir

import "testing"

func TestNaming(t *testing.T) {
	for in, want := range map[string][3]string{
		"organizationalUnits":  {"OrganizationalUnits", "organizationalUnits", "organizational_units"},
		"ORGANIZATIONAL_UNITS": {"OrganizationalUnits", "organizationalUnits", "organizational_units"},
		"HTTPRule":             {"HttpRule", "httpRule", "http_rule"},
		"page_size":            {"PageSize", "pageSize", "page_size"},
	} {
		if got := [3]string{Pascal(in), Camel(in), Snake(in)}; got != want {
			t.Errorf("%s: got %v, want %v", in, got, want)
		}
	}
	for plural, singular := range map[string]string{
		"Availabilities": "Availability", "Holds": "Hold", "Addresses": "Address", "Boxes": "Box", "Class": "Class",
	} {
		if got := Singular(plural); got != singular {
			t.Errorf("Singular(%s) = %s, want %s", plural, got, singular)
		}
	}
	for singular, plural := range map[string]string{"delivery": "deliveries", "hold": "holds", "box": "boxes", "day": "days"} {
		if got := Plural(singular); got != plural {
			t.Errorf("Plural(%s) = %s, want %s", singular, got, plural)
		}
	}
}
