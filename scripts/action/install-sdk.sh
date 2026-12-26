#!/usr/bin/env bash
# Step "Install protoc-gen-sdk" of action.yaml: the release archive when the
# action is used at a release (or version is set), else a build of the
# action's own source.
# Environment: VERSION (input), ACTION_REF (github.action_ref), GH_TOKEN,
# RUNNER_TEMP, GITHUB_PATH, GITHUB_ACTION_PATH.
set -euo pipefail

bin="$RUNNER_TEMP/protoc-gen-sdk-bin"
mkdir -p "$bin"
echo "$bin" >> "$GITHUB_PATH"
# shellcheck disable=SC2153 # VERSION is the input, version the result
version="${VERSION#v}"
if [ -z "$version" ] && [[ "$ACTION_REF" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  version="${ACTION_REF#v}"
fi
if [ -n "$version" ]; then
  # The release archive, checked against the release's checksums.
  arch="$(uname -m | sed 's/x86_64/amd64/; s/aarch64/arm64/')"
  os="$(uname -s | tr '[:upper:]' '[:lower:]')"
  archive="protoc-gen-sdk_${version}_${os}_${arch}.tar.gz"
  dir="$RUNNER_TEMP/protoc-gen-sdk-release"
  mkdir -p "$dir"
  gh release download "v$version" --repo the-protobuf-project/sdk --pattern "$archive" --pattern checksums.txt --dir "$dir"
  (cd "$dir" && grep " $archive\$" checksums.txt | sha256sum -c -)
  tar -xzf "$dir/$archive" -C "$bin" protoc-gen-sdk
else
  # A branch or commit of the action (or a local "uses: ./"): build
  # the action's own source, at that ref.
  go build -C "$GITHUB_ACTION_PATH" -o "$bin/protoc-gen-sdk" ./plugin/cmd/protoc-gen-sdk
fi
"$bin/protoc-gen-sdk" --version
