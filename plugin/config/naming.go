// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package config

// Naming resolves name collisions in SDKs that flatten every proto package
// into one namespace (the Go root package, the TypeScript types barrel).
type Naming struct {
	// Rename maps a message or enum full name to its SDK name:
	// {"protobuf.rfc9073.resource.v1.Resource": "Resource"}.
	Rename map[string]string `yaml:"rename" json:"rename,omitempty"`
	// Collisions are applied, in order, to names that two or more packages
	// declare: each rule prefixes its package's colliding names. A name still
	// declared twice after all rules fails generation.
	Collisions []CollisionRule `yaml:"collisions" json:"collisions,omitempty"`
}

// CollisionRule prefixes the colliding names of one proto package.
type CollisionRule struct {
	// Package is a proto package ("acme.shop.v1"); a trailing ".*"
	// matches its sub-packages too.
	Package string `yaml:"package" json:"package"`
	// Prefix is prepended to each colliding name: "Allocation" turns
	// ErrorReason into AllocationErrorReason.
	Prefix string `yaml:"prefix" json:"prefix"`
	// All prefixes every name of the package, colliding or not.
	All bool `yaml:"all" json:"all,omitempty"`
}

// Errors configures the typed errors.
type Errors struct {
	// Sentinels generates errors.Is sentinels for every reason of every enum
	// with (service.v1.error_domain). Default true.
	Sentinels *bool `yaml:"sentinels" json:"sentinels,omitempty"`
	// Rename maps a reason ("HOLD_NOT_ACTIVE") to its sentinel's name stem
	// ("HoldInactive" gives ErrHoldInactive). A key domain/reason
	// ("fleet.example.com/HOLD_NOT_ACTIVE") renames that domain's reason
	// only, and wins over the bare reason: two domains with one reason
	// would otherwise get one sentinel name.
	Rename map[string]string `yaml:"rename" json:"rename,omitempty"`
	// Domains limits sentinels to these ErrorInfo domains; empty is all.
	Domains []string `yaml:"domains" json:"domains,omitempty"`
}

// SentinelsEnabled reports whether reason sentinels are generated.
func (e Errors) SentinelsEnabled() bool { return e.Sentinels == nil || *e.Sentinels }

// Docs configures README and docs/.
type Docs struct {
	// Title of the README; default "<Title> <Language> SDK".
	Title string `yaml:"title" json:"title,omitempty"`
	// Intro is Markdown placed under the README title.
	Intro string `yaml:"intro" json:"intro,omitempty"`
	// Footer is Markdown appended to the README and every docs page.
	Footer string `yaml:"footer" json:"footer,omitempty"`
	// Recipes are extra README sections, Markdown, in order.
	Recipes []Recipe `yaml:"recipes" json:"recipes,omitempty"`
	// Resources writes docs/<service>.md per service. Default true.
	Resources *bool `yaml:"resources" json:"resources,omitempty"`
}

// ResourcesEnabled reports whether per-service docs pages are written.
func (d Docs) ResourcesEnabled() bool { return d.Resources == nil || *d.Resources }

// Recipe is one README section.
type Recipe struct {
	Title string `yaml:"title" json:"title"`
	Body  string `yaml:"body" json:"body"`
	// Languages are the languages whose README gets it ("go", "typescript", "rust",
	// "python"); empty is every language.
	Languages []string `yaml:"languages" json:"languages,omitempty"`
}

// For reports whether the recipe belongs in lang's README.
func (r Recipe) For(lang string) bool {
	if len(r.Languages) == 0 {
		return true
	}
	for _, l := range r.Languages {
		if l == lang {
			return true
		}
	}
	return false
}
