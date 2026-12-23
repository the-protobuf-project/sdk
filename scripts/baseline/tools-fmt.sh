# shellcheck shell=bash disable=SC2034
# Steps: formatters (ruff, prettier) in private environments. Sourced.

step_ruff() {
  if recorded ruff "$RUFF_VERSION" && [ -x "$PREFIX/bin/ruff" ]; then echo "ruff: up to date"; return 0; fi
  rm -rf "$PREFIX/venv-ruff"; mkdir -p "$PREFIX/bin"
  python3 -m venv "$PREFIX/venv-ruff"
  "$PREFIX/venv-ruff/bin/pip" install --quiet "ruff==$RUFF_VERSION"
  wrapper ruff "$PREFIX/venv-ruff/bin/ruff"
  record ruff "$("$PREFIX/bin/ruff" --version | awk '{print $2}')" "$(sha_file "$PREFIX/venv-ruff/bin/ruff")" \
    "https://pypi.org/project/ruff/$RUFF_VERSION/ (pip into venv-ruff)" "sha256 is of the installed binary"
}

step_prettier() {
  if recorded prettier "$PRETTIER_VERSION" && [ -x "$PREFIX/bin/prettier" ]; then echo "prettier: up to date"; return 0; fi
  rm -rf "$PREFIX/npm-prettier"; mkdir -p "$PREFIX/bin" "$PREFIX/dl/prettier"
  npm install --prefix "$PREFIX/npm-prettier" --no-audit --no-fund "prettier@$PRETTIER_VERSION"
  wrapper prettier "$PREFIX/npm-prettier/node_modules/.bin/prettier"
  url=$(npm view "prettier@$PRETTIER_VERSION" dist.tarball)
  curl -fsSL -o "$PREFIX/dl/prettier/prettier.tgz" "$url"
  record prettier "$("$PREFIX/bin/prettier" --version)" "$(sha_file "$PREFIX/dl/prettier/prettier.tgz")" "$url" "sha256 is of the npm tarball"
}
