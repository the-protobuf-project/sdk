# shellcheck shell=bash disable=SC2034
# Steps: proto include tree and toolchain symlinks. Sourced.

step_include() {
  if [ "$(cat "$PREFIX/include/.baseline-modules" 2>/dev/null)" = "$BUF_GOOGLEAPIS $BUF_SERVICE" ]; then echo "include: up to date"; return 0; fi
  rm -rf "$PREFIX/include"; mkdir -p "$PREFIX/include"
  buf export "$BUF_GOOGLEAPIS" -o "$PREFIX/include"
  buf export "$BUF_SERVICE" -o "$PREFIX/include"
  sha=$(tree_sha "$PREFIX/include")
  echo "$BUF_GOOGLEAPIS $BUF_SERVICE" > "$PREFIX/include/.baseline-modules"
  record include "$BUF_GOOGLEAPIS $BUF_SERVICE" "$sha" "https://$BUF_GOOGLEAPIS https://$BUF_SERVICE" "sha256 is of the exported file tree"
}

step_toolchain() {
  mkdir -p "$PREFIX/toolchain/bin"
  for t in $TOOLCHAIN; do
    p=$(command -v "$t") || { echo "$t not on PATH"; return 1; }
    ln -sfn "$p" "$PREFIX/toolchain/bin/$t"
    case $t in
      go) v=$(go version) ;;
      gofmt) v=$(go version) ;;
      node|npm|protoc|buf|rustc|cargo|cargo-fmt|rustfmt|python3) v=$("$p" --version 2>&1 | head -1) ;;
    esac
    r=$(readlink -f "$p" 2>/dev/null || echo "$p")
    record "toolchain-$t" "$v" "$(sha_file "$r")" "$p (symlink, as found)"
  done
  : > "$PREFIX/toolchain/.list"
  for t in $TOOLCHAIN; do
    printf '%s\t%s\n' "$t" "$(readlink "$PREFIX/toolchain/bin/$t")" >> "$PREFIX/toolchain/.list"
  done
}
