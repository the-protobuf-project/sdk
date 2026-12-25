#!/usr/bin/env bash
# Regenerates this repository from api/: builds the reference images
# api/sdk.yaml lists, runs protoc-gen-sdk over the API with buf, then tidies,
# builds, vets and tests the module.
#
# Needs buf, kiln, protoc-gen-sdk and protoc-gen-go_gapic on PATH (CONTRIBUTING.md).
set -euo pipefail
cd "$(dirname "$0")/../api"
buf build buf.build/acme/billing -o billing.binpb
buf generate
cd ..
go mod tidy
# SDK_SKIP_TESTS=1 stops after generating (the GitHub Action's test: false).
if [ -n "${SDK_SKIP_TESTS:-}" ]; then exit 0; fi
go build ./...
go vet ./...
go test ./...
