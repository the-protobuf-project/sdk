#!/usr/bin/env bash
# Runs the Google API linter (api-linter) over the example API, with no rule
# disabled: the example is what readers copy, and protoc-gen-sdk recognizes
# AIP shapes, so the example holds itself to AIP. api-linter reads a
# descriptor set, which buf builds with the module's dependencies.
set -euo pipefail
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
cd "$root/examples/acme"
buf build -o "$tmp/acme.binpb" --as-file-descriptor-set
files=$(cd proto && find acme -name '*.proto' -not -path 'acme/sdk/*' | sort)
# shellcheck disable=SC2086
api-linter --descriptor-set-in "$tmp/acme.binpb" --proto-path proto --set-exit-status $files
echo "api-linter: clean"
