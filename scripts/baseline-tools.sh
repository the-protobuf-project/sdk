#!/usr/bin/env bash
# Builds the private tool prefix that captures the output of the OLD
# protoc-gen-sdk (commit 99c3ceb) before the port to kiln.
#
#   scripts/baseline-tools.sh           build or refresh the prefix (idempotent)
#   scripts/baseline-tools.sh --check   verify every entry; exit 1 naming what is missing
#
# BASELINE_PREFIX is required: the directory of the prefix. It holds src/ bin/ include/ toolchain/bin/ and VERSIONS. A step that
# fails (a pinned artefact missing for this platform, say) is recorded in
# failures.d/ and the rest go on; nothing is substituted for a pinned tool.
set -u

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
LIB=$ROOT/scripts/baseline
. "$LIB/tools-lib.sh"
. "$LIB/tools-build.sh"
. "$LIB/tools-fetch.sh"
. "$LIB/tools-fmt.sh"
. "$LIB/tools-gapic.sh"
. "$LIB/tools-env.sh"

# check: every entry the prefix must hold; prints each one missing.
check() {
  missing=0
  miss() { echo "missing: $*"; missing=1; }
  [ "$(cat "$PREFIX/src/.baseline-commit" 2>/dev/null | cut -c1-7)" = "$BASE_COMMIT" ] || miss "src/ at $BASE_COMMIT"
  [ -f "$PREFIX/src/go.mod" ] || miss "src/go.mod"
  for t in $BIN_TOOLS; do
    [ -x "$PREFIX/bin/$t" ] || miss "bin/$t"
    [ -f "$REC/$t" ] || miss "VERSIONS entry $t"
  done
  [ -f "$PREFIX/include/google/api/annotations.proto" ] || miss "include/google/api/annotations.proto"
  [ "$(cat "$PREFIX/include/.baseline-modules" 2>/dev/null)" = "$BUF_GOOGLEAPIS $BUF_SERVICE" ] || miss "include/ of both buf modules"
  for t in $TOOLCHAIN; do
    [ -x "$PREFIX/toolchain/bin/$t" ] || miss "toolchain/bin/$t"
    [ -f "$REC/toolchain-$t" ] || miss "VERSIONS entry toolchain-$t"
  done
  [ -f "$REC/venv-gapic-py-python" ] || miss "VERSIONS entry venv-gapic-py-python"
  [ -f "$REC/src" ] && [ -f "$REC/include" ] || miss "VERSIONS entries src, include"
  [ -s "$PREFIX/VERSIONS" ] || miss "VERSIONS"
  for f in "$FAIL"/*; do [ -f "$f" ] && { echo "failed step: $(head -1 "$f")"; missing=1; }; done
  [ $missing -eq 0 ] && echo "baseline prefix ok: $PREFIX"
  return $missing
}

assemble() {
  { for f in "$REC"/*; do cat "$f"; done; } | LC_ALL=C sort > "$PREFIX/VERSIONS"
}

case "${1:-}" in
  --check) check; exit $? ;;
  "") ;;
  *) echo "usage: $0 [--check]" >&2; exit 2 ;;
esac

mkdir -p "$PREFIX/bin" "$PREFIX/dl"
run_step src step_src
run_step protoc-gen-sdk step_sdk
run_step protoc-gen-go_gapic step_go_gapic
run_step librarian step_librarian
run_step taplo step_taplo
run_step ruff step_ruff
run_step prettier step_prettier
run_step protoc-gen-python_gapic step_gapic_python
run_step pandoc step_pandoc
run_step protoc-gen-typescript_gapic step_gapic_typescript
run_step include step_include
run_step toolchain step_toolchain
assemble
check
