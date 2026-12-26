// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package pipeline

import (
	"strings"
)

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
