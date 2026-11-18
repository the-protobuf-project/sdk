// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package pipeline holds the parts of a generated SDK repository's GitHub
// workflows that are the same in every language:
//
//   - the sandbox: a CI job that starts the API server sdk.yaml's sandbox
//     compose file pins, at its latest release, and runs the examples
//     against it (Dependabot moves the pin to each new release);
//   - Dependabot's auto-merge of updates that pass CI;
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

// ComposePath is where the sandbox compose file is copied in a repository.
const ComposePath = "sandbox/compose.yaml"

// AutoMergePath is the auto-merge workflow's path in a repository.
const AutoMergePath = ".github/workflows/dependabot-auto-merge.yaml"

// Sandbox is the CI job running the examples against the sandbox server,
// as YAML under jobs: (indented two spaces). setup is the language's steps
// before the examples run (checkout is included), as YAML list items
// indented six spaces; run is the shell script that runs the examples. It
// is "" when sdk.yaml has no sandbox.
func Sandbox(sb *config.Sandbox, setup, run string) string {
	if sb == nil {
		return ""
	}
	var env []string
	keys := make([]string, 0, len(sb.Env))
	for k := range sb.Env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		env = append(env, fmt.Sprintf("      %s: %q", k, sb.Env[k]))
	}
	var b strings.Builder
	b.WriteString(`  sandbox:
    name: Examples against the API server (sandbox)
    runs-on: ubuntu-latest
    # The server is the release sandbox/compose.yaml pins; Dependabot opens
    # a pull request for each new one, and this job tests it.
    env:
`)
	b.WriteString(strings.Join(env, "\n") + "\n")
	b.WriteString(`    steps:
      - uses: actions/checkout@v7
`)
	b.WriteString(strings.TrimRight(setup, "\n") + "\n")
	b.WriteString("      - name: Start the sandbox\n        run: docker compose -f " + ComposePath + " up -d\n")
	if sb.Ready != "" {
		fmt.Fprintf(&b, `      - name: Wait until it is ready
        run: |
          for _ in $(seq 90); do
            curl -fsS %q >/dev/null && exit 0
            sleep 2
          done
          echo "::error::the sandbox never answered %s"
          exit 1
`, sb.Ready, sb.Ready)
	}
	b.WriteString("      - name: Run the examples\n        run: |\n")
	for _, l := range strings.Split(strings.TrimRight(run, "\n"), "\n") {
		b.WriteString("          " + l + "\n")
	}
	b.WriteString(`      - name: Sandbox logs
        if: failure()
        run: docker compose -f ` + ComposePath + ` logs --no-color
      - name: Tested against
        if: always()
        run: |
          {
            echo "### Sandbox"
            docker compose -f ` + ComposePath + ` config --images | sed 's/^/- /'
          } >> "$GITHUB_STEP_SUMMARY"
`)
	return b.String()
}

// Dependabot is the sandbox's entry under updates: in dependabot.yaml
// (indented two spaces), so a new server release opens a pull request; ""
// without a sandbox.
func Dependabot(sb *config.Sandbox) string {
	if sb == nil {
		return ""
	}
	return `  # The API server the sandbox runs: each release is a pull request, which
  # CI's sandbox job tests the examples against.
  - package-ecosystem: docker-compose
    directory: /sandbox
    schedule:
      interval: daily
    groups:
      sandbox:
        patterns: ["*"]
`
}

// AutoMerge is the workflow that merges Dependabot's pull requests once the
// checks branch protection requires pass. Major version updates are left
// for a person.
func AutoMerge() []byte {
	return []byte(`name: Dependabot auto-merge

# Turns on GitHub's auto-merge for Dependabot's pull requests: GitHub merges
# when every check that main's branch protection requires has passed, so
# make CI's jobs required checks (Settings -> Branches). A failing check
# leaves the pull request open. Major version updates are left for a person
# to read. Only Dependabot's own pull requests, checked by the event's actor
# and the pull request's author both.

on:
  pull_request:
    branches: [main]
    types: [opened, reopened, synchronize, ready_for_review]

concurrency:
  group: ${{ github.workflow }}-${{ github.event.pull_request.number }}
  cancel-in-progress: true

permissions:
  contents: write
  pull-requests: write

jobs:
  auto-merge:
    name: Enable auto-merge
    runs-on: ubuntu-latest
    if: github.actor == 'dependabot[bot]' && github.event.pull_request.user.login == 'dependabot[bot]'
    steps:
      - id: metadata
        uses: dependabot/fetch-metadata@v3
        with:
          github-token: ${{ secrets.GITHUB_TOKEN }}
      - name: Merge once the required checks pass
        if: steps.metadata.outputs.update-type != 'version-update:semver-major'
        env:
          PR: ${{ github.event.pull_request.html_url }}
          GH_TOKEN: ${{ secrets.GITHUB_TOKEN }}
          DEPS: ${{ steps.metadata.outputs.dependency-names }}
          UPDATE: ${{ steps.metadata.outputs.update-type }}
        run: |
          echo "Auto-merging $DEPS ($UPDATE) once CI passes"
          gh pr merge --auto --squash "$PR"
`)
}

// Triggers are the release workflow's on: entries (indented two spaces):
// a version tag, and CI completing on main.
const Triggers = `  push:
    tags: ['v*']
  # A Dependabot update of the dependencies, merged and green on main, is
  # released as the next patch version (the version job decides).
  workflow_run:
    workflows: [CI]
    types: [completed]
    branches: [main]
`

// Version is the release workflow's first job (YAML under jobs:, indented
// two spaces). Its output tag is the version to release: the pushed tag, or,
// after a Dependabot update that changed any of manifests merged with CI
// green, the next patch version, which it tags. It is "" when there is
// nothing to release. Output auto is "true" for the latter.
func Version(manifests []string) string {
	return `  version:
    name: Version
    runs-on: ubuntu-latest
    if: >-
      github.event_name == 'push' ||
      (github.event.workflow_run.conclusion == 'success' &&
       github.event.workflow_run.event == 'push' &&
       github.event.workflow_run.head_commit.author.name == 'dependabot[bot]')
    permissions:
      contents: write
    outputs:
      tag: ${{ steps.version.outputs.tag }}
      auto: ${{ steps.version.outputs.auto }}
    steps:
      - uses: actions/checkout@v7
        with:
          ref: ${{ github.event.workflow_run.head_sha || github.sha }}
          fetch-depth: 0
      - id: version
        name: Decide the version
        env:
          MANIFESTS: ` + strings.Join(manifests, " ") + `
        run: |
          if [ "$GITHUB_EVENT_NAME" = push ]; then
            echo "tag=$GITHUB_REF_NAME" >> "$GITHUB_OUTPUT"
            echo "auto=false" >> "$GITHUB_OUTPUT"
            exit 0
          fi
          last="$(git describe --tags --abbrev=0 --match 'v[0-9]*' 2>/dev/null || true)"
          if [ -z "$last" ]; then
            echo "No release yet: the first one is tagged by hand."
            exit 0
          fi
          # shellcheck disable=SC2086
          if git diff --quiet "$last" HEAD -- $MANIFESTS; then
            echo "No dependency changed since $last: nothing to release."
            exit 0
          fi
          base="${last#v}"
          base="${base%%-*}"
          IFS=. read -r major minor patch <<< "$base"
          next="v$major.$minor.$((patch + 1))"
          git tag "$next" HEAD
          git push origin "$next"
          echo "tag=$next" >> "$GITHUB_OUTPUT"
          echo "auto=true" >> "$GITHUB_OUTPUT"
`
}

// Notes is the release job's step writing notes.md (a YAML list item,
// indented six spaces): the tag's CHANGELOG.md section, or, for an automatic
// patch release, the commits since the previous release. TAG and AUTO come
// from the version job.
const Notes = `      - name: Release notes
        run: |
          if [ "$AUTO" = true ]; then
            prev="$(git describe --tags --abbrev=0 --match 'v[0-9]*' "$TAG^" 2>/dev/null || true)"
            {
              echo "Dependency updates, released automatically:"
              echo
              git log --format='- %s' "${prev:+$prev..}$TAG"
            } > notes.md
            exit 0
          fi
          version="${TAG#v}"
          awk -v v="$version" '
            /^## / { if (found) exit; if (index($0, "[" v "]")) { found = 1; next } }
            found { print }
          ' CHANGELOG.md > notes.md
          if [ ! -s notes.md ]; then
            echo "::error::CHANGELOG.md has no '## [$version]' section"
            exit 1
          fi
`

// Files are the files the pipeline adds to every repository, by path: the
// auto-merge workflow and, with a sandbox, its compose file, also under api/
// beside sdk.yaml so the repository can regenerate itself.
func Files(cfg *config.SDK) (map[string][]byte, error) {
	out := map[string][]byte{AutoMergePath: AutoMerge()}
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
