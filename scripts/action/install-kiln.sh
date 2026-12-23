#!/usr/bin/env bash
# Step "Install kiln" of action.yaml: the pinned kiln release binary, checked
# against its sha256 before it is extracted, put on PATH. protoc-gen-sdk runs
# kiln under buf generate and protoc. Keep the version and the checksums the
# same as in .github/actions/setup-kiln/action.yaml.
# Environment: KILN_VERSION, SHA_LINUX_AMD64, SHA_LINUX_ARM64,
# SHA_DARWIN_AMD64, SHA_DARWIN_ARM64; RUNNER_OS, RUNNER_ARCH, RUNNER_TEMP and
# GITHUB_PATH from the runner.
set -euo pipefail

case "$RUNNER_OS/$RUNNER_ARCH" in
  Linux/X64)   platform=linux-amd64;  want=$SHA_LINUX_AMD64 ;;
  Linux/ARM64) platform=linux-arm64;  want=$SHA_LINUX_ARM64 ;;
  macOS/X64)   platform=darwin-amd64; want=$SHA_DARWIN_AMD64 ;;
  macOS/ARM64) platform=darwin-arm64; want=$SHA_DARWIN_ARM64 ;;
  *)
    echo "::error::no kiln $KILN_VERSION release for $RUNNER_OS/$RUNNER_ARCH (linux and macOS on amd64 and arm64 only)"
    exit 1
    ;;
esac
archive="kiln-$KILN_VERSION-$platform.tar.gz"
cd "$RUNNER_TEMP"
curl -fsSLO "https://github.com/the-protobuf-project/kiln/releases/download/$KILN_VERSION/$archive"
if command -v sha256sum >/dev/null; then
  got=$(sha256sum "$archive" | cut -d' ' -f1)
else
  got=$(shasum -a 256 "$archive" | cut -d' ' -f1)
fi
if [[ "$got" != "$want" ]]; then
  echo "::error::sha256 mismatch for $archive: expected $want, got $got"
  exit 1
fi
mkdir -p kiln-bin
tar -xzf "$archive" -C kiln-bin kiln
echo "$RUNNER_TEMP/kiln-bin" >> "$GITHUB_PATH"
"$RUNNER_TEMP/kiln-bin/kiln" --version
