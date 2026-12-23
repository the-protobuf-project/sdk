# shellcheck shell=bash disable=SC2034
# Steps: pinned release binaries (go_gapic, librarian, taplo). Sourced.

step_go_gapic() {
  if recorded protoc-gen-go_gapic "v$GAPIC_GO_VERSION" && [ -x "$PREFIX/bin/protoc-gen-go_gapic" ]; then
    echo "protoc-gen-go_gapic: up to date"; return 0
  fi
  mkdir -p "$PREFIX/bin"
  go install "github.com/googleapis/gapic-generator-go/cmd/protoc-gen-go_gapic@v$GAPIC_GO_VERSION"
  mod=$(go version -m "$PREFIX/bin/protoc-gen-go_gapic" | awk '$1=="mod"{print $3}')
  [ "$mod" = "v$GAPIC_GO_VERSION" ] || { echo "built $mod, wanted v$GAPIC_GO_VERSION"; return 1; }
  record protoc-gen-go_gapic "$mod" "$(sha_file "$PREFIX/bin/protoc-gen-go_gapic")" \
    "https://github.com/googleapis/gapic-generator-go/tree/v$GAPIC_GO_VERSION (go install, verified by sum.golang.org)"
}

step_librarian() {
  if recorded librarian "$LIBRARIAN_VERSION" && [ -x "$PREFIX/bin/librarian" ]; then
    echo "librarian: up to date"; return 0
  fi
  dir=$PREFIX/dl/librarian; rm -rf "$dir"; mkdir -p "$dir" "$PREFIX/bin"
  archive="librarian_${LIBRARIAN_VERSION}_$(host_os)_$(host_arch).tar.gz"
  gh release download "rs-v$LIBRARIAN_VERSION" --repo the-protobuf-project/gapic --pattern "$archive" --pattern checksums.txt --dir "$dir"
  (cd "$dir" && grep " $archive\$" checksums.txt | shasum -a 256 -c -)
  tar -xzf "$dir/$archive" -C "$PREFIX/bin" ./librarian
  rep=$("$PREFIX/bin/librarian" version 2>&1 | head -1)
  record librarian "$LIBRARIAN_VERSION (binary reports: $rep)" "$(sha_file "$dir/$archive")" \
    "https://github.com/the-protobuf-project/gapic/releases/tag/rs-v$LIBRARIAN_VERSION ($archive)" "sha256 is of the archive, checked against checksums.txt"
}

step_taplo() {
  if recorded taplo "$TAPLO_VERSION" && [ -x "$PREFIX/bin/taplo" ]; then
    echo "taplo: up to date"; return 0
  fi
  dir=$PREFIX/dl/taplo; rm -rf "$dir"; mkdir -p "$dir" "$PREFIX/bin"
  arch=$(host_arch | sed 's/arm64/aarch64/; s/amd64/x86_64/')
  asset="taplo-$(host_os)-$arch.gz"
  url="https://github.com/tamasfe/taplo/releases/download/$TAPLO_VERSION/$asset"
  curl -fsSL -o "$dir/$asset" "$url"
  sum=$(sha_file "$dir/$asset")
  # test.yaml pins digests for linux only; for this platform use the
  # digest GitHub computed for the release asset, when it has one.
  want=$(gh api "repos/tamasfe/taplo/releases/tags/$TAPLO_VERSION" --jq ".assets[]|select(.name==\"$asset\").digest" 2>/dev/null | sed 's/^sha256://')
  note="sha256 is of the .gz, matches the GitHub asset digest"
  if [ -z "$want" ]; then note="no pinned or published digest for $asset; sha256 is trust on first use"
  elif [ "$want" != "$sum" ]; then echo "digest mismatch: $sum vs $want"; return 1; fi
  gunzip -c "$dir/$asset" > "$PREFIX/bin/taplo"; chmod +x "$PREFIX/bin/taplo"
  record taplo "$("$PREFIX/bin/taplo" --version | awk '{print $NF}')" "$sum" "$url" "$note"
}
