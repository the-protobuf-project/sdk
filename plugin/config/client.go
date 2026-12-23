// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package config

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
