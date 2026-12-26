// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package config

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
