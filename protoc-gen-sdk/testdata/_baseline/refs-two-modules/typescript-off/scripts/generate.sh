#!/usr/bin/env bash
# Regenerates this repository from api/: builds the reference images
# api/sdk.yaml lists, runs protoc-gen-sdk over the API with buf, then
# installs, type-checks, lints, tests and builds the package.
#
# Needs buf, protoc-gen-sdk, protoc-gen-typescript_gapic and Node.js on PATH
# (CONTRIBUTING.md).
set -euo pipefail
cd "$(dirname "$0")/../api"
buf build buf.build/acme/billing -o billing.binpb
buf generate
cd ..
npm install --no-audit --no-fund
# SDK_SKIP_TESTS=1 stops after generating (the GitHub Action's test: false).
if [ -n "${SDK_SKIP_TESTS:-}" ]; then exit 0; fi
npm run typecheck
npm run lint
npm test
npm run build
