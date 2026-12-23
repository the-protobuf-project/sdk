# shellcheck shell=bash disable=SC2034
# Steps: the Python and TypeScript GAPIC generators, at the versions the
# built protoc-gen-sdk reports as its defaults. Sourced.

# gapic_version LANGUAGE: what "protoc-gen-sdk --gapic-version" prints for
# the language's sample sdk.yaml (testdata/<language>/acme/sdk.yaml).
gapic_version() {
  "$PREFIX/bin/protoc-gen-sdk" --gapic-version "$1" "$PREFIX/src/testdata/$1/acme/sdk.yaml"
}

step_gapic_python() {
  v=$(gapic_version python)
  if recorded protoc-gen-python_gapic "$v" && [ -x "$PREFIX/bin/protoc-gen-python_gapic" ]; then echo "python gapic $v: up to date"; return 0; fi
  rm -rf "$PREFIX/venv-gapic-py"; mkdir -p "$PREFIX/bin"
  python3 -m venv "$PREFIX/venv-gapic-py"
  # As action.yaml installs it (pypandoc_binary bundles pandoc).
  "$PREFIX/venv-gapic-py/bin/pip" install --quiet "gapic-generator==$v" pypandoc_binary
  exe="$PREFIX/venv-gapic-py/bin/protoc-gen-python_gapic"
  [ -x "$exe" ] || { echo "no protoc-gen-python_gapic in the venv"; ls "$PREFIX/venv-gapic-py/bin"; return 1; }
  wrapper protoc-gen-python_gapic "$exe"
  got=$("$PREFIX/venv-gapic-py/bin/pip" show gapic-generator | awk '/^Version:/{print $2}')
  record protoc-gen-python_gapic "$got" "$(sha_file "$exe")" "https://pypi.org/project/gapic-generator/$v/ (pip into venv-gapic-py)" "default from protoc-gen-sdk: $v; sha256 is of the console script"
}

step_gapic_typescript() {
  v=$(gapic_version typescript)
  if recorded protoc-gen-typescript_gapic "$v" && [ -x "$PREFIX/bin/protoc-gen-typescript_gapic" ]; then echo "typescript gapic $v: up to date"; return 0; fi
  dir=$PREFIX/gapic-ts; rm -rf "$dir"; mkdir -p "$dir" "$PREFIX/bin"
  gh release download "ts-v$v" --repo the-protobuf-project/gapic --pattern '*.tar.gz' --dir "$dir"
  tar_=$(ls "$dir"/*.tar.gz | head -1)
  sum=$(sha_file "$tar_")
  tar -xzf "$tar_" -C "$dir"
  plugin=$(find "$dir" -name protoc-plugin.js -path '*typescript/src*' | head -1)
  [ -n "$plugin" ] || { echo "no protoc-plugin.js in the archive"; return 1; }
  (cd "$(dirname "$plugin")/../../.." && npm install --omit=dev --no-audit --no-fund && npm install --no-save nunjucks)
  wrapper protoc-gen-typescript_gapic node "$plugin"
  record protoc-gen-typescript_gapic "$v" "$sum" "https://github.com/the-protobuf-project/gapic/releases/tag/ts-v$v" "default from protoc-gen-sdk: $v; sha256 is of the release tarball; version is the release tag"
}
