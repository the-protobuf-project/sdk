#!/usr/bin/env bash
# Run by bazel-contrib's release_ruleset workflow (release.yaml) at the
# release tag, from the repository root, after the Bazel tests pass.
# release_ruleset runs this exact path, so it stays a shell script.
#
# Writes the source archive of the Bazel module tpp_sdk,
# tpp_sdk-<version>.tar.gz, which that workflow attests
# (tpp_sdk-<version>.tar.gz.intoto.jsonl) and attaches to the release, and
# prints the release notes on stdout.
#
# Usage: .github/workflows/release_prep.sh v0.9.0

set -euo pipefail

TAG="$1"
VERSION="${TAG#v}"
if [[ "$TAG" != v* || ! "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]; then
  echo "release tag must look like v1.2.3, got '$TAG'" >&2
  exit 1
fi
REPO="${GITHUB_REPOSITORY:-the-protobuf-project/sdk}"
PREFIX="tpp_sdk-$VERSION"
ARCHIVE="$PREFIX.tar.gz"

# The BCR rejects an archive whose MODULE.bazel names another version.
# (The verify job runs scripts/set-version.sh --check too.)
if ! grep -q "^    version = \"$VERSION\",$" MODULE.bazel; then
  echo "MODULE.bazel does not name version $VERSION; run scripts/set-version.sh first" >&2
  exit 1
fi

# What the module needs, as it is at the tag, and nothing else: go.mod and
# go.sum (go_deps reads them), the plugin with the templates it embeds
# (plugin/), the command (protoc-gen-sdk), the test helper (internal) and e2e.
# Not the test cases (testdata, large), the examples, the docs or the schema.
# The files that name the kiln release are there because plugin/version's BUILD
# file lists them. git archive leaves out what is not committed.
git archive --format=tar --prefix="$PREFIX/" HEAD -- \
  MODULE.bazel BUILD.bazel .bazelignore .bazelrc .bazelversion \
  go.mod go.sum doc.go action.yaml LICENSE NOTICE \
  .github/actions/setup-kiln/action.yaml .github/release/goreleaser.yaml \
  plugin internal protoc-gen-sdk e2e \
  ':(exclude)protoc-gen-sdk/testdata' \
  | gzip -n > "$ARCHIVE"
sha256sum "$ARCHIVE" > "$ARCHIVE.sha256"

cat <<EOF
## sdk $TAG

\`protoc-gen-sdk\` is a kiln plugin that generates a complete SDK repository
per language from a protobuf/AIP API and \`sdk.yaml\`: one client for every
service, typed errors, auto-paging, per-service and per-call options, README,
docs, examples, tests and CI. Google's GAPIC generators are the engine
underneath. It reads kiln's API graph; under protoc and buf it runs kiln, so
kiln must be installed or \`KILN\` must name it.

### Install

Homebrew (installs kiln as well):

\`\`\`sh
brew install the-protobuf-project/tap/protoc-gen-sdk
\`\`\`

Go:

\`\`\`sh
go install github.com/the-protobuf-project/sdk/protoc-gen-sdk@$TAG
\`\`\`

Or download a binary for your platform below.

### Bazel

\`tpp_sdk\` on the Bazel Central Registry:

\`\`\`starlark
bazel_dep(name = "tpp_sdk", version = "$VERSION")
\`\`\`

| Target | What it is |
| - | - |
| \`@tpp_sdk//protoc-gen-sdk\` | the plugin |
| \`@tpp_sdk//protoc-gen-sdk/bazel:kiln\` | the kiln the plugin runs |
| \`@tpp_sdk//protoc-gen-sdk/bazel:defs.bzl\` | \`sdk_compile\` |

The Go code needs a Go 1.27 SDK: declare one with \`go_sdk\` of rules_go.

The archive carries SLSA build provenance (\`$ARCHIVE.intoto.jsonl\`):

\`\`\`sh
gh attestation verify $ARCHIVE --repo $REPO --signer-repo bazel-contrib/.github
\`\`\`
EOF
