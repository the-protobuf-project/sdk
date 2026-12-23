#!/usr/bin/env bash
# Stamps a release version into MODULE.bazel at the repository root, before the
# release is tagged. The Bazel Central Registry takes the version from
# MODULE.bazel at the tag, so it must name the version being released.
#
#   scripts/set-version.sh 0.9.0           stamp it
#   scripts/set-version.sh --check v0.9.0  fail unless it is stamped
#
# It changes only the version in module(...), not the one of a bazel_dep.
#
# This repository has no MODULE.bazel yet (the Bazel files come in a later
# change). Until then the script checks the version's syntax and stops with
# status 0 and a note: there is nothing to stamp, and no other file holds the
# version (release binaries get it from goreleaser's -X flag at build time).
# Once MODULE.bazel exists, it is stamped and checked as above.

set -euo pipefail
cd "$(dirname "$0")/.."

check=false
if [[ "${1:-}" == "--check" ]]; then
  check=true
  shift
fi
version="${1:-}"
version="${version#v}"
if [[ ! "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]; then
  echo "usage: scripts/set-version.sh [--check] X.Y.Z[-prerelease]   (got '${1:-}')" >&2
  exit 2
fi

file=MODULE.bazel
if [[ ! -f "$file" ]]; then
  echo "$file: not found in $(pwd): nothing to stamp or check ($version is a valid version)" >&2
  exit 0
fi

# The first version = "..." inside the module(...) call.
pattern='^(module\((?:[^)]*?)\bversion\s*=\s*)"[^"]*"'
if ! perl -0ne "exit !/$pattern/s" "$file"; then
  echo "$file: no version in module(...)" >&2
  exit 1
fi
if $check; then
  if ! perl -0ne "/$pattern/s; exit \$& !~ /\"\Q$version\E\"\z/" "$file"; then
    echo "$file does not name version $version" >&2
    exit 1
  fi
else
  perl -0pi -e "s/$pattern/\${1}\"$version\"/s" "$file"
  echo "set $file to $version"
fi
