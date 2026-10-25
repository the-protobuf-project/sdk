#!/usr/bin/env bash
# Regenerates this repository from api/: builds the reference images
# api/sdk.yaml lists, runs protoc-gen-sdk over the API with buf, then
# installs the package and runs its tests, ruff and mypy.
#
# Needs buf, protoc-gen-sdk and protoc-gen-python_gapic on PATH
# (CONTRIBUTING.md).
set -euo pipefail
cd "$(dirname "$0")/../api"
rm -rf ../src/acme/_gapic
buf generate
cd ..
pip install -e '.[dev]'
pytest
ruff check .
mypy
