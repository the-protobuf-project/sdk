#!/usr/bin/env bash
# Step "Install GAPIC" of action.yaml: the language's GAPIC generator, in the
# bin directory protoc-gen-sdk's install step put on PATH. Runs in the SDK's
# directory.
# Environment: LANGUAGE, GAPIC_VERSION (inputs), GH_TOKEN, RUNNER_TEMP.
set -euo pipefail

# Default: what api/sdk.yaml sets, else protoc-gen-sdk's default.
version="${GAPIC_VERSION:-$(protoc-gen-sdk --gapic-version "$LANGUAGE")}"
echo "GAPIC $LANGUAGE $version"
case "$LANGUAGE" in
  go)
    GOBIN="$RUNNER_TEMP/protoc-gen-sdk-bin" go install "github.com/googleapis/gapic-generator-go/cmd/protoc-gen-go_gapic@v$version"
    ;;
  python)
    # GAPIC renders proto comments as RST through pypandoc, which
    # needs a pandoc binary; pypandoc_binary's wheels bundle one.
    pip install "gapic-generator==$version" pypandoc_binary
    ;;
  typescript)
    # GAPIC TypeScript as the-protobuf-project/gapic releases it.
    dir="$RUNNER_TEMP/gapic-ts"
    mkdir -p "$dir"
    gh release download "ts-v$version" --repo the-protobuf-project/gapic --pattern '*.tar.gz' --dir "$dir"
    tar -xzf "$dir"/*.tar.gz -C "$dir"
    plugin="$(find "$dir" -name protoc-plugin.js -path '*typescript/src*' | head -1)"
    (cd "$(dirname "$plugin")/../../.." && npm install --omit=dev --no-audit --no-fund && npm install --no-save nunjucks)
    printf '#!/bin/sh\nexec node "%s" "$@"\n' "$plugin" > "$RUNNER_TEMP/protoc-gen-sdk-bin/protoc-gen-typescript_gapic"
    chmod +x "$RUNNER_TEMP/protoc-gen-sdk-bin/protoc-gen-typescript_gapic"
    ;;
  rust)
    # librarian as the-protobuf-project/gapic releases it, checked
    # against the release's checksums; taplo (librarian formats
    # Cargo.toml with it) pinned by digest.
    bin="$RUNNER_TEMP/protoc-gen-sdk-bin"
    arch="$(uname -m | sed 's/x86_64/amd64/; s/aarch64/arm64/')"
    archive="librarian_${version}_linux_${arch}.tar.gz"
    dir="$RUNNER_TEMP/librarian"
    mkdir -p "$dir"
    gh release download "rs-v$version" --repo the-protobuf-project/gapic --pattern "$archive" --pattern checksums.txt --dir "$dir"
    (cd "$dir" && grep " $archive\$" checksums.txt | sha256sum -c -)
    tar -xzf "$dir/$archive" -C "$bin" ./librarian
    case "$arch" in
      amd64) taplo=taplo-linux-x86_64.gz sum=8fe196b894ccf9072f98d4e1013a180306e17d244830b03986ee5e8eabeb6156 ;;
      arm64) taplo=taplo-linux-aarch64.gz sum=033681d01eec8376c3fd38fa3703c79316f5e14bb013d859943b60a07bccdcc3 ;;
    esac
    curl -fsSL -o "$dir/$taplo" "https://github.com/tamasfe/taplo/releases/download/0.10.0/$taplo"
    echo "$sum  $dir/$taplo" | sha256sum -c -
    gunzip -c "$dir/$taplo" > "$bin/taplo"
    chmod +x "$bin/taplo"
    ;;
esac
