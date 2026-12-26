#!/usr/bin/env bash
# Step "Check the inputs" of action.yaml. Runs in the SDK's directory.
# Environment: LANGUAGE, MODULE, COMMIT (inputs of the action).
set -euo pipefail

case "$LANGUAGE" in
  go|typescript|python|rust) ;;
  *) echo "::error::language must be go, typescript, python or rust, not '$LANGUAGE'"; exit 1 ;;
esac
[ -f api/sdk.yaml ] || { echo "::error::no api/sdk.yaml: run this action in a repository protoc-gen-sdk generated"; exit 1; }
if [ -n "$MODULE" ]; then
  [[ "$MODULE" =~ ^buf\.build/[A-Za-z0-9._-]+/[A-Za-z0-9._-]+$ ]] || { echo "::error::bad module '$MODULE'"; exit 1; }
  [[ "$COMMIT" =~ ^[A-Za-z0-9._-]+$ ]] || { echo "::error::bad commit '$COMMIT'"; exit 1; }
fi
