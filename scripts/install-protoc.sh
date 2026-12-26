#!/usr/bin/env bash
# install-protoc.sh DEST
#
# Installs protoc 37.0 (the version of the baseline: scripts/baseline) from its
# official release archive for this machine's OS and CPU, checked against a
# sha256 written below, into DEST: DEST/bin/protoc and DEST/include/google/protobuf.
# Linux x86_64 and aarch64, macOS arm64 and x86_64. In GitHub Actions, DEST/bin
# is also put on PATH of the later steps.
#
# The digests are those of the assets of
# https://github.com/protocolbuffers/protobuf/releases/tag/v37.0: computed from
# the downloaded files on 2026-12-26 and equal to the digests that GitHub
# shows for these assets (gh release view v37.0 --json assets). The release
# publishes no checksum file.

set -euo pipefail

version=37.0
[ $# -eq 1 ] || { echo "usage: $0 DEST" >&2; exit 2; }
dest=$1

case "$(uname -s)/$(uname -m)" in
	Linux/x86_64)           platform=linux-x86_64;  want=afa8f4004b4c8f446c03359258f6819d57bf061e6a92d5d52b42949a28c6ba88 ;;
	Linux/aarch64|Linux/arm64) platform=linux-aarch_64; want=65c266336ad9eaa4ba9eea385ba33f226286dedb04f299bc428f359bafa78460 ;;
	Darwin/arm64)           platform=osx-aarch_64;  want=72926acc267c6da43ae81b8d1ba099c700a6a453d517e44ee12980f05cd59be5 ;;
	Darwin/x86_64)          platform=osx-x86_64;    want=2ae4e1a0ca71e5739b744671869cce9fde774191d49da2fe88a945c2f8429cea ;;
	*) echo "install-protoc: no protoc $version archive for $(uname -s)/$(uname -m)" >&2; exit 1 ;;
esac

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
archive="protoc-$version-$platform.zip"
curl -fsSL -o "$tmp/$archive" "https://github.com/protocolbuffers/protobuf/releases/download/v$version/$archive"
if command -v sha256sum >/dev/null 2>&1; then
	got=$(sha256sum "$tmp/$archive" | cut -d' ' -f1)
else
	got=$(shasum -a 256 "$tmp/$archive" | cut -d' ' -f1)
fi
if [ "$got" != "$want" ]; then
	echo "install-protoc: $archive has sha256 $got, want $want" >&2
	exit 1
fi
mkdir -p "$dest"
unzip -q -o "$tmp/$archive" -d "$dest"
if [ -n "${GITHUB_PATH:-}" ]; then echo "$(cd "$dest" && pwd -P)/bin" >> "$GITHUB_PATH"; fi
"$dest/bin/protoc" --version
