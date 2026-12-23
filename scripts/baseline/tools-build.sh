# shellcheck shell=bash disable=SC2034
# Steps: the pristine source and the old protoc-gen-sdk. Sourced.

step_src() {
  full=$(git -C "$ROOT" rev-parse --verify "$BASE_COMMIT^{commit}")
  if [ "$(cat "$PREFIX/src/.baseline-commit" 2>/dev/null)" = "$full" ]; then
    echo "src: up to date at $full"; return 0
  fi
  rm -rf "$PREFIX/src"; mkdir -p "$PREFIX/src"
  git -C "$ROOT" archive "$full" | tar -x -C "$PREFIX/src"
  sha=$(tree_sha "$PREFIX/src")
  echo "$full" > "$PREFIX/src/.baseline-commit"
  record src "$full" "$sha" "git archive $BASE_COMMIT of this repository" "sha256 is of the file tree"
}

step_sdk() {
  full=$(cat "$PREFIX/src/.baseline-commit")
  if recorded protoc-gen-sdk "$full" && [ -x "$PREFIX/bin/protoc-gen-sdk" ]; then
    echo "protoc-gen-sdk: up to date"; return 0
  fi
  mkdir -p "$PREFIX/bin"
  # The variable and flags are those of .github/release/goreleaser.yaml.
  (cd "$PREFIX/src" && go build -ldflags "-X github.com/the-protobuf-project/sdk/plugin/version.Version=$SDK_VERSION" \
    -o "$PREFIX/bin/protoc-gen-sdk" ./plugin/cmd/protoc-gen-sdk)
  v=$("$PREFIX/bin/protoc-gen-sdk" --version)
  record protoc-gen-sdk "${v#protoc-gen-sdk }" "$(sha_file "$PREFIX/bin/protoc-gen-sdk")" "git:$full (built from src/)" "commit $full"
}
