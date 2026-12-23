#!/usr/bin/env bash
# Step "Move the released module's pin" of action.yaml. Runs in the SDK's api/
# directory. Every pin of the module, in sdk.yaml (input and references) and
# buf.gen.yaml, moves to the released commit.
# Environment: MODULE, COMMIT (inputs of the action).
set -euo pipefail

sed -i -E "s#(${MODULE//./\\.})(:[A-Za-z0-9._-]+)?#\1:${COMMIT}#g" sdk.yaml buf.gen.yaml
