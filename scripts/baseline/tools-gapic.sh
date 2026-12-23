# shellcheck shell=bash disable=SC2034
# Steps: the Python and TypeScript GAPIC generators, at the versions the
# built protoc-gen-sdk reports as its defaults. Sourced.

# gapic_version LANGUAGE: what "protoc-gen-sdk --gapic-version" prints for
# the language's sample sdk.yaml (testdata/<language>/acme/sdk.yaml).
gapic_version() {
  "$PREFIX/bin/protoc-gen-sdk" --gapic-version "$1" "$PREFIX/src/testdata/$1/acme/sdk.yaml"
}

# record_venv_python: the interpreter the GAPIC venv really uses, read from its
# pyvenv.cfg (never from toolchain/bin/python3, which can be another Python:
# the venv is made by the python3 first on PATH when it is built, the link by
# the python3 first on PATH of a later run). Does not touch the venv.
record_venv_python() {
  cfg=$PREFIX/venv-gapic-py/pyvenv.cfg
  [ -f "$cfg" ] || { echo "no pyvenv.cfg in venv-gapic-py"; return 1; }
  pv=$(awk -F' = ' '$1=="version"{print $2}' "$cfg")
  pe=$(awk -F' = ' '$1=="executable"{print $2}' "$cfg")
  [ -n "$pv" ] && [ -x "$pe" ] || { echo "pyvenv.cfg has no usable version or executable"; return 1; }
  record venv-gapic-py-python "Python $pv" "$(sha_file "$pe")" "$pe (pyvenv.cfg of venv-gapic-py)" "the interpreter of the GAPIC venv; the python3 link in toolchain/bin may be another Python"
}

step_gapic_python() {
  v=$(gapic_version python)
  if recorded protoc-gen-python_gapic "$v" && [ -x "$PREFIX/bin/protoc-gen-python_gapic" ]; then
    record_venv_python; echo "python gapic $v: up to date"; return 0
  fi
  rm -rf "$PREFIX/venv-gapic-py"; mkdir -p "$PREFIX/bin"
  python3 -m venv "$PREFIX/venv-gapic-py"
  # As action.yaml installs it (pypandoc_binary bundles pandoc).
  "$PREFIX/venv-gapic-py/bin/pip" install --quiet "gapic-generator==$v" pypandoc_binary
  exe="$PREFIX/venv-gapic-py/bin/protoc-gen-python_gapic"
  [ -x "$exe" ] || { echo "no protoc-gen-python_gapic in the venv"; ls "$PREFIX/venv-gapic-py/bin"; return 1; }
  wrapper protoc-gen-python_gapic "$exe"
  got=$("$PREFIX/venv-gapic-py/bin/pip" show gapic-generator | awk '/^Version:/{print $2}')
  record protoc-gen-python_gapic "$got" "$(sha_file "$exe")" "https://pypi.org/project/gapic-generator/$v/ (pip into venv-gapic-py)" "default from protoc-gen-sdk: $v; sha256 is of the console script"
  record_venv_python
}

# step_pandoc: pypandoc_binary bundles a pandoc for one CPU; where that one
# cannot run (an x86_64 pandoc on arm64 with no Rosetta, as in the arm64
# wheel of 1.17), the same pandoc version is fetched for this machine into
# pandoc/bin/pandoc, checked against the release's digest. env.sh then points
# PYPANDOC_PANDOC at it, only when the bundled one cannot run.
step_pandoc() {
  b=$(ls "$PREFIX"/venv-gapic-py/lib/python*/site-packages/pypandoc/files/pandoc 2>/dev/null | head -1)
  [ -n "$b" ] || { echo "pandoc: no pypandoc_binary in venv-gapic-py"; return 0; }
  if "$b" --version >/dev/null 2>&1; then rm -f "$REC/pandoc"; echo "pandoc: the bundled one runs"; return 0; fi
  v=$(strings "$b" | sed -n 's/^pandoc-\([0-9][0-9.]*\)-inplace$/\1/p' | head -1)
  [ -n "$v" ] || { echo "pandoc: cannot read the bundled version"; return 1; }
  if recorded pandoc "$v" && [ -x "$PREFIX/pandoc/bin/pandoc" ]; then echo "pandoc $v: up to date"; return 0; fi
  [ "$(host_os)/$(host_arch)" = darwin/arm64 ] || { echo "pandoc: no recipe for $(host_os)/$(host_arch)"; return 1; }
  asset=pandoc-$v-arm64-macOS.zip
  want=$(gh api "repos/jgm/pandoc/releases/tags/$v" --jq ".assets[] | select(.name==\"$asset\") | .digest" | sed 's/^sha256://')
  [ -n "$want" ] || { echo "pandoc: no digest for $asset"; return 1; }
  mkdir -p "$PREFIX/dl"; rm -rf "$PREFIX/pandoc" "$PREFIX/dl/pandoc-x"
  curl -fsSL -o "$PREFIX/dl/$asset" "https://github.com/jgm/pandoc/releases/download/$v/$asset"
  [ "$(sha_file "$PREFIX/dl/$asset")" = "$want" ] || { echo "pandoc: sha256 of $asset differs from the release digest $want"; return 1; }
  mkdir -p "$PREFIX/dl/pandoc-x" "$PREFIX/pandoc/bin"
  unzip -q "$PREFIX/dl/$asset" -d "$PREFIX/dl/pandoc-x"
  cp "$PREFIX/dl/pandoc-x/pandoc-$v-arm64/bin/pandoc" "$PREFIX/pandoc/bin/pandoc"
  [ "$("$PREFIX/pandoc/bin/pandoc" --version | head -1)" = "pandoc $v" ] || { echo "pandoc: wrong version"; return 1; }
  record pandoc "$v" "$want" "https://github.com/jgm/pandoc/releases/download/$v/$asset" "used only because the pandoc bundled in pypandoc_binary $("$PREFIX/venv-gapic-py/bin/pip" show pypandoc_binary | awk '/^Version:/{print $2}') (pypandoc/files/pandoc) is $(file -b "$b" | sed 's/Mach-O 64-bit executable //') and cannot run here (no Rosetta); same version $v; sha256 is of the zip, checked against the release digest"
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
