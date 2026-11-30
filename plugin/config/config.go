// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package config reads sdk.yaml, the one file that says what an SDK is: its
// name, which services the client serves and under which names, how the
// client connects and authenticates, how name collisions between proto
// packages are resolved, the README and docs settings, the license, the
// publish targets, and each language's package and options.
//
// It is the protoc-gen-sdk analog of Stainless's stainless.yml. The JSON
// Schema at schema/sdk.schema.json describes the same shape for editors.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// SDK is a parsed sdk.yaml.
type SDK struct {
	// Version of the file format; 1.
	Version int `yaml:"version" json:"version"`
	// Name is the SDK's name: the Go package, the client's name in docs, the
	// default of every language's package name ("acme").
	Name string `yaml:"name" json:"name"`
	// Title is the human name in READMEs ("acme").
	Title string `yaml:"title" json:"title,omitempty"`
	// Description is one or two sentences for the README and package docs.
	Description string `yaml:"description" json:"description,omitempty"`
	// Organization owns the generated repositories ("shokki-engineering").
	Organization string `yaml:"organization" json:"organization,omitempty"`
	// Homepage is the API's home page, linked from READMEs.
	Homepage string `yaml:"homepage" json:"homepage,omitempty"`

	License   License             `yaml:"license" json:"license"`
	Client    Client              `yaml:"client" json:"client"`
	Source    Source              `yaml:"source" json:"source"`
	Services  []Service           `yaml:"services" json:"services"`
	Resources map[string]Resource `yaml:"resources" json:"resources,omitempty"`
	Methods   map[string]Method   `yaml:"methods" json:"methods,omitempty"`
	Naming    Naming              `yaml:"naming" json:"naming"`
	Errors    Errors              `yaml:"errors" json:"errors"`
	Docs      Docs                `yaml:"docs" json:"docs"`
	Publish   Publish             `yaml:"publish" json:"publish"`
	Languages Languages           `yaml:"languages" json:"languages"`

	// Dir is the directory sdk.yaml was read from; relative paths in it
	// (custom files) resolve against it. Not part of the file.
	Dir string `yaml:"-" json:"-"`
	// Raw is the file's bytes, copied into each generated repository so it
	// can regenerate itself. Not part of the file.
	Raw []byte `yaml:"-" json:"-"`
}

// License is the generated repositories' license.
type License struct {
	// SPDX identifier: Apache-2.0, MIT, BSD-3-Clause, or another; the first
	// three have their full text built in, others need File.
	SPDX string `yaml:"spdx" json:"spdx"`
	// Copyright line holder and year: "2026 Shokki Engineering".
	Copyright string `yaml:"copyright" json:"copyright,omitempty"`
	// File is a license text to use instead of the built-in one, relative
	// to sdk.yaml.
	File string `yaml:"file" json:"file,omitempty"`
	// Notice writes a NOTICE file (Apache-2.0 convention).
	Notice bool `yaml:"notice" json:"notice,omitempty"`
	// Header puts "Copyright ... / SPDX-License-Identifier: ..." at the top
	// of every generated source file.
	Header *bool `yaml:"header" json:"header,omitempty"`
}

// HeaderEnabled reports whether source files get the license header.
func (l License) HeaderEnabled() bool { return l.Header == nil || *l.Header }

// Client is how the generated client connects by default.
type Client struct {
	// Endpoint is host:port of the gRPC server ("api.example.com:443"), or
	// a Unix socket as gRPC names it ("unix:///run/api.sock", "unix:api.sock";
	// Go and Python only). Empty: the first selected service's
	// google.api.default_host, port 443.
	Endpoint string `yaml:"endpoint" json:"endpoint,omitempty"`
	// TLS connects with TLS by default; false is plaintext (local servers).
	TLS *bool `yaml:"tls" json:"tls,omitempty"`
	// EnvPrefix names the environment variables the client reads:
	// <PREFIX>_ENDPOINT, <PREFIX>_INSECURE and the auth variable. Default:
	// the SDK name upper-cased.
	EnvPrefix string `yaml:"env_prefix" json:"env_prefix,omitempty"`
	Auth      Auth   `yaml:"auth" json:"auth"`
	// Metadata is sent with every call (gRPC metadata, lower-case keys).
	Metadata map[string]string `yaml:"metadata" json:"metadata,omitempty"`
	// Timeout is the default per-call timeout as a Go duration ("30s").
	// Empty: none.
	Timeout string `yaml:"timeout" json:"timeout,omitempty"`
	// MaxRetries is how often a call that failed with UNAVAILABLE is retried
	// by default (with exponential backoff). Default 2.
	MaxRetries *int `yaml:"max_retries" json:"max_retries,omitempty"`
}

// TLSEnabled reports whether the client uses TLS by default.
func (c Client) TLSEnabled() bool { return c.TLS == nil || *c.TLS }

// Retries is the default retry count.
func (c Client) Retries() int {
	if c.MaxRetries == nil {
		return 2
	}
	return *c.MaxRetries
}

// Auth kinds.
const (
	AuthNone   = "none"
	AuthBearer = "bearer"
	AuthAPIKey = "api_key"
)

// Auth is how the client authenticates every call.
type Auth struct {
	// Type: none, bearer (authorization: Bearer <token>) or api_key (a
	// metadata header carrying the key).
	Type string `yaml:"type" json:"type,omitempty"`
	// Header carrying an api_key ("x-api-key"); ignored for bearer, which is
	// always "authorization".
	Header string `yaml:"header" json:"header,omitempty"`
	// Env is the environment variable the credential is read from when the
	// caller passes none. Default <PREFIX>_API_KEY or <PREFIX>_TOKEN.
	Env string `yaml:"env" json:"env,omitempty"`
}

// Source is what the API comes from, so the generated repository can
// regenerate itself: its api/buf.gen.yaml generates Input, with every
// reference image built first.
type Source struct {
	// Input is the buf input the API is generated from: a BSR module with
	// its commit or label ("buf.build/acme/shop:v1.2.0"),
	// or a git or directory input buf accepts.
	Input string `yaml:"input" json:"input,omitempty"`
	// References are other modules whose services the SDK also covers (the
	// a shared module's services). buf runs a plugin once per input, so
	// they come in as descriptor-set images, the way protokit's References
	// do: `buf build <module> -o <image>`. Their selected services are
	// generated like the input's.
	References []Reference `yaml:"references" json:"references,omitempty"`
	// Plugin is what the regenerate workflow go-installs, package@version.
	// Default github.com/the-protobuf-project/sdk/plugin/cmd/protoc-gen-sdk
	// at this generator's version (latest for a dev build).
	Plugin string `yaml:"plugin" json:"plugin,omitempty"`
}

// Reference is one reference image.
type Reference struct {
	// Module is the BSR module, with commit or label, the image is built
	// from.
	Module string `yaml:"module" json:"module"`
	// Image is the image's path, relative to sdk.yaml.
	Image string `yaml:"image" json:"image"`
}

// Service selects one proto service for the client.
type Service struct {
	// Proto is the service's full name: "acme.shop.v1.ShelfService".
	Proto string `yaml:"proto" json:"proto"`
	// Name is the client field (PascalCase): "Shelves". Default: the plural of
	// the service's primary resource, else the service name without
	// "Service".
	Name string `yaml:"name" json:"name,omitempty"`
	// Key is the service's name in option.WithService and config: "shelves".
	// Default: Name in snake_case.
	Key string `yaml:"key" json:"key,omitempty"`
	// Type is the facade type's name ("ShelfService"). Default: Name
	// singularized + "Service".
	Type string `yaml:"type" json:"type,omitempty"`
	// Nest lists other selected services (by Name) also reachable as fields
	// of this one: Sites with nest [Resources] gives client.Sites.Resources.
	Nest []string `yaml:"nest" json:"nest,omitempty"`
	// Hidden keeps the service off the client's top level; it stays
	// reachable through the services that nest it.
	Hidden bool `yaml:"hidden" json:"hidden,omitempty"`
	// Doc replaces the service's proto comment in generated docs.
	Doc string `yaml:"doc" json:"doc,omitempty"`
	// Endpoint is this service's default endpoint when it differs from the
	// client's.
	Endpoint string `yaml:"endpoint" json:"endpoint,omitempty"`
}

// Resource overrides the naming of one resource type.
type Resource struct {
	// Singular, lowerCamel: "site".
	Singular string `yaml:"singular" json:"singular,omitempty"`
	// Plural, lowerCamel: "sites".
	Plural string `yaml:"plural" json:"plural,omitempty"`
}

// Method overrides one method, keyed by its full name
// ("acme.shop.v1.ShelfService.CreateBook").
type Method struct {
	// Name is the SDK verb ("New").
	Name string `yaml:"name" json:"name,omitempty"`
	// Exclude leaves the method out of the SDK.
	Exclude bool `yaml:"exclude" json:"exclude,omitempty"`
}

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

// Publish configures the generated CI/CD.
type Publish struct {
	// Regenerate is the workflow that reruns the generator.
	Regenerate Regenerate `yaml:"regenerate" json:"regenerate"`
	// Changelog seeds CHANGELOG.md; default true.
	Changelog *bool `yaml:"changelog" json:"changelog,omitempty"`
	// Sandbox is the API server CI runs the examples against; none when
	// unset.
	Sandbox *Sandbox `yaml:"sandbox" json:"sandbox,omitempty"`
}

// Sandbox is the API server each SDK repository's CI starts and runs its
// examples against. Its compose file pins the server's release; Dependabot
// opens a pull request for each new one, so every release is tested.
type Sandbox struct {
	// Compose is a Docker Compose file, relative to sdk.yaml, copied to
	// sandbox/compose.yaml in each repository.
	Compose string `yaml:"compose" json:"compose"`
	// Ready is a URL polled until it answers 2xx before the examples run.
	Ready string `yaml:"ready" json:"ready,omitempty"`
	// Env is the examples' environment: the endpoint, plaintext, and
	// whatever else they read.
	Env map[string]string `yaml:"env" json:"env,omitempty"`
}

// Regenerate is the regenerate workflow's triggers.
type Regenerate struct {
	// Event is the repository_dispatch type that triggers it; default
	// "api-release".
	Event string `yaml:"event" json:"event,omitempty"`
	// Schedule is a cron line; default weekly, "0 6 * * 1".
	Schedule string `yaml:"schedule" json:"schedule,omitempty"`
}

// Languages holds each language's settings.
type Languages struct {
	Go         *Go         `yaml:"go" json:"go,omitempty"`
	TypeScript *TypeScript `yaml:"typescript" json:"typescript,omitempty"`
	Python     *Python     `yaml:"python" json:"python,omitempty"`
	Rust       *Rust       `yaml:"rust" json:"rust,omitempty"`
}

// The levels of languages.go.output.
const (
	OutputTypes = "types"
	OutputGRPC  = "grpc"
	OutputSDK   = "sdk"
)

// Go is the Go SDK's settings.
type Go struct {
	// Module path: "github.com/acme/acme-go".
	Module string `yaml:"module" json:"module"`
	// Package name of the root package; default the SDK name.
	Package string `yaml:"package" json:"package,omitempty"`
	// Repository on GitHub, "owner/name"; default from Module.
	Repository string `yaml:"repository" json:"repository,omitempty"`
	// Output is how much the backend generates, each level including the
	// one before: "types" (the pb/ message packages), "grpc" (plus their
	// gRPC client stubs: a plain gRPC client library, no GAPIC needed), or
	// "sdk" (plus GAPIC, the client, docs, examples, tests and CI). Default
	// "sdk".
	Output string `yaml:"output" json:"output,omitempty"`
	// GoVersion is go.mod's go line; default "1.26".
	GoVersion string `yaml:"go_version" json:"go_version,omitempty"`
	// GAPIC configures the protoc-gen-go_gapic subprocess.
	GAPIC GAPIC `yaml:"gapic" json:"gapic"`
	// Dependencies overrides go.mod's require versions by module path.
	Dependencies map[string]string `yaml:"dependencies" json:"dependencies,omitempty"`
	// CustomFiles is a directory, relative to sdk.yaml, copied verbatim into
	// the repository (helpers, hand-written examples). A custom file wins
	// over a generated one of the same path.
	CustomFiles string `yaml:"custom_files" json:"custom_files,omitempty"`
	// Examples writes examples/<service>/main.go skeletons; default true.
	Examples *bool `yaml:"examples" json:"examples,omitempty"`
	// Lint is the golangci-lint version CI runs; default "latest".
	Lint string `yaml:"lint" json:"lint,omitempty"`
}

// ExamplesEnabled reports whether example skeletons are written.
func (g *Go) ExamplesEnabled() bool { return g.Examples == nil || *g.Examples }

// GAPIC is the protoc-gen-go_gapic subprocess.
type GAPIC struct {
	// Plugin is the executable, on PATH or a path; default
	// "protoc-gen-go_gapic" (brew install the-protobuf-project/tap/protoc-gen-go-gapic).
	Plugin string `yaml:"plugin" json:"plugin,omitempty"`
	// Version the CI installs (go install ...gapic-generator-go/cmd/protoc-gen-go_gapic@v<Version>).
	Version string `yaml:"version" json:"version,omitempty"`
	// ServiceConfig is a gRPC service config JSON (retry policies), relative
	// to sdk.yaml, handed to GAPIC.
	ServiceConfig string `yaml:"service_config" json:"service_config,omitempty"`
}

// TypeScript is the TypeScript SDK's settings (see typescript.go for its
// defaults).
type TypeScript struct {
	// Package on npm: "@acme/shop".
	Package string `yaml:"package" json:"package"`
	// Repository on GitHub, "owner/name"; default
	// <organization>/<name>-typescript.
	Repository string `yaml:"repository" json:"repository,omitempty"`
	// CustomFiles as for Go.
	CustomFiles string `yaml:"custom_files" json:"custom_files,omitempty"`
	// Client is the client class's name ("Acme"); its errors' base class is
	// <Client>Error. Default: the SDK name in PascalCase.
	Client string `yaml:"client" json:"client,omitempty"`
	// NodeVersion is the Node.js major CI runs on and package.json's engines
	// floor; default "22".
	NodeVersion string `yaml:"node_version" json:"node_version,omitempty"`
	// GAPIC configures the protoc-gen-typescript_gapic subprocess; Version is
	// the release (the-protobuf-project/gapic ts-v<Version>) CI installs.
	GAPIC GAPIC `yaml:"gapic" json:"gapic"`
	// Dependencies overrides package.json versions by npm package name.
	Dependencies map[string]string `yaml:"dependencies" json:"dependencies,omitempty"`
	// Examples writes examples/<service>.ts; default true.
	Examples *bool `yaml:"examples" json:"examples,omitempty"`
}

// Python is the Python SDK's settings (see python.go for its defaults).
type Python struct {
	// Package is the distribution on PyPI: "acme-shop".
	Package    string `yaml:"package" json:"package"`
	Repository string `yaml:"repository" json:"repository,omitempty"`
	// Module is the import name; default Package with - replaced by _.
	Module      string `yaml:"module" json:"module,omitempty"`
	CustomFiles string `yaml:"custom_files" json:"custom_files,omitempty"`
	// Client is the client class's name ("Acme"); the asyncio client is
	// "Async" + Client. Default: the SDK name in PascalCase.
	Client string `yaml:"client" json:"client,omitempty"`
	// PythonVersion is the oldest Python supported, "3.10" or later;
	// default "3.10".
	PythonVersion string `yaml:"python_version" json:"python_version,omitempty"`
	// GAPIC configures the protoc-gen-python_gapic subprocess
	// (service_config is its retry-config).
	GAPIC GAPIC `yaml:"gapic" json:"gapic"`
	// Dependencies overrides pyproject.toml's requirement specifiers by
	// distribution: {grpcio: ">=1.70"}.
	Dependencies map[string]string `yaml:"dependencies" json:"dependencies,omitempty"`
	// Examples writes examples/<service>.py skeletons; default true.
	Examples *bool `yaml:"examples" json:"examples,omitempty"`
}

// Rust is the Rust SDK's settings (see rust.go for its defaults).
type Rust struct {
	// Crate is the facade crate on crates.io: "acme-shop".
	Crate      string `yaml:"crate" json:"crate"`
	Repository string `yaml:"repository" json:"repository,omitempty"`
	// Client is the client type's name ("Acme"); its error type is
	// <Client>Error. Default: the SDK name in PascalCase.
	Client      string `yaml:"client" json:"client,omitempty"`
	CustomFiles string `yaml:"custom_files" json:"custom_files,omitempty"`
	// RustVersion is Cargo.toml's rust-version (the MSRV) and the toolchain
	// CI pins; default "1.91".
	RustVersion string `yaml:"rust_version" json:"rust_version,omitempty"`
	// GAPIC configures librarian, the Rust GAPIC generator: Plugin is the
	// librarian executable, Version the release
	// (the-protobuf-project/gapic rs-v<Version>) CI installs.
	GAPIC GAPIC `yaml:"gapic" json:"gapic"`
	// Dependencies overrides Cargo.toml versions by crate name.
	Dependencies map[string]string `yaml:"dependencies" json:"dependencies,omitempty"`
	// Examples writes examples/<service>.rs; default true.
	Examples *bool `yaml:"examples" json:"examples,omitempty"`
}

// Load reads and validates sdk.yaml at path.
func Load(path string) (*SDK, error) {
	if path == "" {
		return nil, errors.New("sdk: no config: pass config=<path to sdk.yaml>")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("sdk: read config: %w", err)
	}
	c, err := Parse(b)
	if err != nil {
		return nil, fmt.Errorf("sdk: %s: %w", path, err)
	}
	c.Dir = filepath.Dir(path)
	// Files sdk.yaml names resolve against its directory, known only here.
	if sb := c.Publish.Sandbox; sb != nil {
		if _, err := os.Stat(filepath.Join(c.Dir, sb.Compose)); err != nil {
			return nil, fmt.Errorf("sdk: %s: publish.sandbox.compose: %w", path, err)
		}
	}
	return c, nil
}

// GAPICVersion is the GAPIC generator version lang ("go", "typescript", "rust",
// "python") generates with: sdk.yaml's, else the default.
func (c *SDK) GAPICVersion(lang string) (string, error) {
	switch {
	case lang == "go" && c.Languages.Go != nil:
		return c.Languages.Go.GAPIC.Version, nil
	case lang == "typescript" && c.Languages.TypeScript != nil:
		return c.Languages.TypeScript.GAPIC.Version, nil
	case lang == "python" && c.Languages.Python != nil:
		return c.Languages.Python.GAPIC.Version, nil
	case lang == "rust" && c.Languages.Rust != nil:
		return c.Languages.Rust.GAPIC.Version, nil
	}
	return "", fmt.Errorf("sdk: languages.%s is not configured", lang)
}

// Parse decodes and validates sdk.yaml's bytes. Unknown keys are errors, so
// a typo fails instead of being ignored.
func Parse(b []byte) (*SDK, error) {
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	c := &SDK{}
	if err := dec.Decode(c); err != nil {
		return nil, err
	}
	c.Raw = b
	c.defaults()
	if err := c.validate(); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *SDK) defaults() {
	if c.Version == 0 {
		c.Version = 1
	}
	if c.Title == "" {
		c.Title = c.Name
	}
	if c.License.SPDX == "" {
		c.License.SPDX = "Apache-2.0"
	}
	if c.Client.EnvPrefix == "" {
		c.Client.EnvPrefix = strings.ToUpper(strings.ReplaceAll(c.Name, "-", "_"))
	}
	if c.Client.Auth.Type == "" {
		c.Client.Auth.Type = AuthNone
	}
	switch c.Client.Auth.Type {
	case AuthAPIKey:
		if c.Client.Auth.Header == "" {
			c.Client.Auth.Header = "x-api-key"
		}
		if c.Client.Auth.Env == "" {
			c.Client.Auth.Env = c.Client.EnvPrefix + "_API_KEY"
		}
	case AuthBearer:
		c.Client.Auth.Header = "authorization"
		if c.Client.Auth.Env == "" {
			c.Client.Auth.Env = c.Client.EnvPrefix + "_TOKEN"
		}
	}
	if c.Publish.Regenerate.Event == "" {
		c.Publish.Regenerate.Event = "api-release"
	}
	if c.Publish.Regenerate.Schedule == "" {
		c.Publish.Regenerate.Schedule = "0 6 * * 1"
	}
	if g := c.Languages.Go; g != nil {
		if g.Package == "" {
			g.Package = strings.ReplaceAll(strings.ToLower(c.Name), "-", "")
		}
		if g.Repository == "" {
			g.Repository = strings.TrimPrefix(g.Module, "github.com/")
		}
		if g.GoVersion == "" {
			g.GoVersion = "1.26"
		}
		if g.Output == "" {
			g.Output = OutputSDK
		}
		if g.GAPIC.Plugin == "" {
			g.GAPIC.Plugin = "protoc-gen-go_gapic"
		}
		if g.GAPIC.Version == "" {
			g.GAPIC.Version = "0.65.0"
		}
		if g.Lint == "" {
			g.Lint = "latest"
		}
	}
	if p := c.Languages.Python; p != nil {
		p.defaults(c)
	}
	if t := c.Languages.TypeScript; t != nil {
		t.defaults(c)
	}
	if r := c.Languages.Rust; r != nil {
		r.defaults(c)
	}
}

var (
	identRE   = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*$`)
	keyRE     = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	nameRE    = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	protoName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)+$`)
)

func (c *SDK) validate() error {
	var errs []string
	add := func(format string, args ...any) { errs = append(errs, fmt.Sprintf(format, args...)) }
	if c.Version != 1 {
		add("version: %d is not supported; use 1", c.Version)
	}
	if !nameRE.MatchString(c.Name) {
		add("name: %q must be lower-case letters, digits and dashes, starting with a letter", c.Name)
	}
	switch c.Client.Auth.Type {
	case AuthNone, AuthBearer, AuthAPIKey:
	default:
		add("client.auth.type: %q is not one of none, bearer, api_key", c.Client.Auth.Type)
	}
	if sb := c.Publish.Sandbox; sb != nil && sb.Compose == "" {
		add("publish.sandbox.compose: required")
	}
	seenProto, seenName := map[string]bool{}, map[string]bool{}
	for i, s := range c.Services {
		if !protoName.MatchString(s.Proto) {
			add("services[%d].proto: %q is not a full proto service name", i, s.Proto)
		}
		if seenProto[s.Proto] {
			add("services[%d].proto: %s is selected twice", i, s.Proto)
		}
		seenProto[s.Proto] = true
		if s.Name != "" {
			if !identRE.MatchString(s.Name) {
				add("services[%d].name: %q must be a PascalCase identifier", i, s.Name)
			}
			if seenName[s.Name] {
				add("services[%d].name: %s names two services", i, s.Name)
			}
			seenName[s.Name] = true
		}
		if s.Key != "" && !keyRE.MatchString(s.Key) {
			add("services[%d].key: %q must be snake_case", i, s.Key)
		}
		if s.Type != "" && !identRE.MatchString(s.Type) {
			add("services[%d].type: %q must be a PascalCase identifier", i, s.Type)
		}
	}
	for full, n := range c.Naming.Rename {
		if !protoName.MatchString(full) {
			add("naming.rename: %q is not a full proto name", full)
		}
		if !identRE.MatchString(n) {
			add("naming.rename[%s]: %q must be a PascalCase identifier", full, n)
		}
	}
	for i, r := range c.Naming.Collisions {
		if r.Package == "" || !identRE.MatchString(r.Prefix) {
			add("naming.collisions[%d]: needs a package and a PascalCase prefix", i)
		}
	}
	for full, m := range c.Methods {
		if !protoName.MatchString(full) {
			add("methods: %q is not a full method name (package.Service.Method)", full)
		}
		if m.Name != "" && !identRE.MatchString(m.Name) {
			add("methods[%s].name: %q must be a PascalCase identifier", full, m.Name)
		}
	}
	if g := c.Languages.Go; g != nil {
		if g.Module == "" {
			add("languages.go.module: required")
		}
		switch g.Output {
		case OutputTypes, OutputGRPC, OutputSDK:
		default:
			add("languages.go.output: %q is not one of types, grpc, sdk", g.Output)
		}
		if !regexp.MustCompile(`^[a-z][a-z0-9_]*$`).MatchString(g.Package) {
			add("languages.go.package: %q is not a Go package name", g.Package)
		}
	}
	if p := c.Languages.Python; p != nil {
		p.validate(add)
	}
	if t := c.Languages.TypeScript; t != nil {
		t.validate(add)
	}
	if r := c.Languages.Rust; r != nil {
		r.validate(add)
	}
	if c.Client.Timeout != "" {
		if _, err := parseDuration(c.Client.Timeout); err != nil {
			add("client.timeout: %v", err)
		}
	}
	if len(errs) > 0 {
		sort.Strings(errs)
		return errors.New("invalid sdk.yaml:\n  " + strings.Join(errs, "\n  "))
	}
	return nil
}

// ServiceByProto finds the selected service with the given full name.
func (c *SDK) ServiceByProto(full string) (Service, bool) {
	for _, s := range c.Services {
		if s.Proto == full {
			return s, true
		}
	}
	return Service{}, false
}

// SandboxCompose is the sandbox's compose file, or nil without a sandbox.
func (c *SDK) SandboxCompose() ([]byte, error) {
	if c.Publish.Sandbox == nil {
		return nil, nil
	}
	return os.ReadFile(filepath.Join(c.Dir, c.Publish.Sandbox.Compose))
}
