# shellcheck shell=bash disable=SC2034
# Shared helpers of scripts/baseline-tools.sh. Sourced, never run.

BASE_COMMIT=99c3ceb
if [ -z "${BASELINE_PREFIX:-}" ]; then
  echo "$0: BASELINE_PREFIX is not set (the directory of the baseline tools)" >&2
  exit 2
fi
PREFIX=$BASELINE_PREFIX
SDK_VERSION=0.3.0
GAPIC_GO_VERSION=0.65.0
LIBRARIAN_VERSION=0.53.0
TAPLO_VERSION=0.10.0
RUFF_VERSION=0.17.5
PRETTIER_VERSION=3.6.2
BUF_GOOGLEAPIS=buf.build/googleapis/googleapis:8ac61b9e502343289c8c42b17aa5b245
BUF_SERVICE=buf.build/the-protobuf-project/service:762d14895f404b728d04fcbaa1604083

# Tools every run must leave in bin/, and the toolchain symlinks.
BIN_TOOLS="protoc-gen-sdk protoc-gen-go_gapic librarian taplo ruff prettier protoc-gen-python_gapic protoc-gen-typescript_gapic"
# rustc, cargo, cargo-fmt, rustfmt: the Rust backend (rustfmt) and librarian (cargo, cargo fmt, taplo).
TOOLCHAIN="go gofmt node npm python3 rustc cargo cargo-fmt rustfmt protoc buf"

export GOCACHE=${GOCACHE:-$PREFIX/gocache}
export GOMODCACHE=$PREFIX/gomodcache
export GOTOOLCHAIN=local
export GOFLAGS=
export GOBIN=$PREFIX/bin
export PIP_DISABLE_PIP_VERSION_CHECK=1

REC=$PREFIX/versions.d
FAIL=$PREFIX/failures.d
LOGS=$PREFIX/logs

sha_file() { shasum -a 256 "$1" | cut -d' ' -f1; }

tree_sha() {
  (cd "$1" && find . -type f -print0 | LC_ALL=C sort -z | xargs -0 shasum -a 256 | shasum -a 256 | cut -d' ' -f1)
}

# record NAME VERSION SHA256 URL [NOTE]: one tab-separated VERSIONS line.
record() {
  mkdir -p "$REC"
  printf '%s\t%s\t%s\t%s\t%s\n' "$1" "$2" "$3" "$4" "${5:--}" > "$REC/$1"
}

# recorded NAME NEEDLE: the record exists and mentions NEEDLE.
recorded() { [ -f "$REC/$1" ] && grep -qF -- "$2" "$REC/$1"; }

# run_step NAME FUNCTION: runs FUNCTION with errexit in a subshell, logs
# it, and on failure leaves the reason in failures.d/NAME.
run_step() {
  mkdir -p "$LOGS" "$FAIL"
  echo "== $1"
  ( set -e; "$2" ) > "$LOGS/$1.log" 2>&1
  rc=$?
  tail -n 3 "$LOGS/$1.log" | sed 's/^/   /'
  if [ $rc -ne 0 ]; then
    { echo "step $1 failed (exit $rc); log $LOGS/$1.log"; tail -n 15 "$LOGS/$1.log"; } > "$FAIL/$1"
    echo "   FAILED"
  else
    rm -f "$FAIL/$1"
  fi
}

host_os() { uname -s | tr '[:upper:]' '[:lower:]'; }
host_arch() { uname -m | sed 's/x86_64/amd64/; s/aarch64/arm64/'; }

# wrapper NAME COMMAND...: bin/NAME execs COMMAND with its arguments.
wrapper() {
  name=$1; shift
  { echo '#!/bin/sh'; printf 'exec'; for a in "$@"; do printf ' "%s"' "$a"; done; echo ' "$@"'; } > "$PREFIX/bin/$name"
  chmod +x "$PREFIX/bin/$name"
}
