// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package python

import "testing"

// The expectations are gapic-generator-python's own (utils.to_snake_case,
// Naming).
func TestGAPICNaming(t *testing.T) {
	for in, want := range map[string]string{
		"QueryFreeBusy":       "query_free_busy",
		"CountStock":          "count_stock",
		"OrganizationalUnits": "organizational_units",
		"HTTPRule":            "http_rule",
		"GetIAMPolicy":        "get_iam_policy",
		"Get2FACode":          "get_2fa_code",
		"ShelfService":        "shelf_service",
	} {
		if got := gapicSnake(in); got != want {
			t.Errorf("gapicSnake(%q) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string]string{
		"acme.shop.v1":                 "acme.shop_v1",
		"protobuf.rfc9073.resource.v1": "protobuf.rfc9073.resource_v1",
		"acme.shop.v1beta2":            "acme.shop_v1beta2",
		"acme.shop":                    "acme.shop",
	} {
		if got := gapicModule(in); got != want {
			t.Errorf("gapicModule(%q) = %q, want %q", in, got, want)
		}
	}
	if fieldAttr("type") != "type_" || fieldAttr("name") != "name" {
		t.Error("fieldAttr does not follow GAPIC's reserved names")
	}
}
