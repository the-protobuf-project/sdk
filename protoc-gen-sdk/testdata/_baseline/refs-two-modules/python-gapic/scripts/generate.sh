#!/usr/bin/env bash
# Regenerates this repository from api/: builds the reference images
# api/sdk.yaml lists, runs protoc-gen-sdk over the API with buf, then
# installs the package and runs its tests, ruff and mypy.
#
# Needs buf, protoc-gen-sdk and protoc-gen-python_gapic on PATH
# (CONTRIBUTING.md).
set -euo pipefail
cd "$(dirname "$0")/../api"
buf build buf.build/acme/billing -o billing.binpb
rm -rf ../src/acme_orders/_gapic
buf generate
cd ..
pip install -e '.[dev]'
# SDK_SKIP_TESTS=1 stops after generating (the GitHub Action's test: false).
if [ -n "${SDK_SKIP_TESTS:-}" ]; then exit 0; fi
pytest
ruff check .
mypy
