// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package pipeline holds the parts of a generated SDK repository's GitHub
// workflows that are the same in every language:
//
//   - the sandbox: a CI job that starts the API server sdk.yaml's sandbox
//     compose file pins, at its latest release, and runs the examples
//     against it (Dependabot moves the pin to each new release);
//   - the release workflow's version job, which on a tag releases that
//     tag, and on a Dependabot dependency update merged and green on main
//     tags and releases the next patch version, so a fixed vulnerability in
//     a dependency reaches users without anyone cutting a release.
//
// Each backend renders its own workflows and places these in them.
package pipeline

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/config"
)

// Files are the files the pipeline adds to every repository, by path: with
// a sandbox, its compose file, also under api/ beside sdk.yaml so the
// repository can regenerate itself. Dependabot's pull requests are not
// auto-merged; a person merges them once CI is green.
func Files(cfg *config.SDK) (map[string][]byte, error) {
	out := map[string][]byte{}
	compose, err := cfg.SandboxCompose()
	if err != nil {
		return nil, fmt.Errorf("sdk: sandbox: %w", err)
	}
	if compose != nil {
		out[ComposePath] = compose
		out["api/"+cfg.Publish.Sandbox.Compose] = compose
	}
	return out, nil
}

// Paths are files' paths in order, for deterministic output.
func Paths(files map[string][]byte) []string {
	out := make([]string, 0, len(files))
	for p := range files {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// RegeneratePath is the regenerate workflow's path in a repository.
const RegeneratePath = ".github/workflows/regenerate.yaml"

// Regenerate is the workflow that regenerates the repository with the
// protoc-gen-sdk GitHub Action and opens a pull request: on the API's
// release (repository_dispatch of type event, which
// the-protobuf-project/sdk/dispatch sends), on schedule, and by hand.
// version is the protoc-gen-sdk that generated the repository; a release
// pins the action to it, a development build to main.
func Regenerate(language, version, event, schedule string) []byte {
	ref := "main"
	if semver.MatchString(version) {
		ref = "v" + strings.TrimPrefix(version, "v")
	}
	return []byte(`name: Regenerate

# Regenerates the repository from the API with the protoc-gen-sdk GitHub
# Action, builds and tests it, and opens a pull request with the result. On
# the API's release (repository_dispatch, type ` + event + `, with
# client_payload {"module": "buf.build/org/name", "commit": "<commit or
# label>"} moving that module's pins), weekly (a new protoc-gen-sdk or
# GAPIC), and by hand.
#
# The pull request is opened by Minerva, the GitHub App whose ID is the
# repository variable MINERVA_APP_ID and whose private key is the secret
# MINERVA_PRIVATE_KEY, so CI runs on it; without them it is opened with
# GITHUB_TOKEN, and CI has to be started by hand.

on:
  repository_dispatch:
    types: [` + event + `]
  schedule:
    - cron: '` + schedule + `'
  workflow_dispatch:

concurrency:
  group: ${{ github.workflow }}
  cancel-in-progress: true

permissions:
  contents: write
  pull-requests: write

jobs:
  regenerate:
    name: Regenerate
    runs-on: ubuntu-latest
    steps:
      - id: minerva
        if: vars.MINERVA_APP_ID != ''
        uses: actions/create-github-app-token@v3
        with:
          app-id: ${{ vars.MINERVA_APP_ID }}
          private-key: ${{ secrets.MINERVA_PRIVATE_KEY }}
      - uses: actions/checkout@v7
      - uses: the-protobuf-project/sdk@` + ref + `
        with:
          language: ` + language + `
          module: ${{ github.event.client_payload.module }}
          commit: ${{ github.event.client_payload.commit }}
          token: ${{ steps.minerva.outputs.token || github.token }}
`)
}

var semver = regexp.MustCompile(`^v?\d+\.\d+\.\d+$`)
