# shellcheck shell=bash disable=SC2034
# Sourced by scripts/diff-baseline.sh: the environment of a run.
#
# The GAPIC programs and the formatters come from one prefix, so a baseline
# can be taken again with the same bytes: BASELINE_PREFIX/bin and
# BASELINE_PREFIX/toolchain/bin come first on PATH, then only /usr/bin and /bin.

[ -n "${BASELINE_PREFIX:-}" ] || { echo "$0: BASELINE_PREFIX is not set (the directory of the baseline tools)" >&2; exit 2; }
RUN_PATH="$BASELINE_PREFIX/bin:$BASELINE_PREFIX/toolchain/bin:/usr/bin:/bin"

# The program that hashes: chosen on the caller's PATH, before it is replaced.
if command -v sha256sum >/dev/null 2>&1; then
	BASELINE_SHA=$(command -v sha256sum)
elif command -v shasum >/dev/null 2>&1; then
	BASELINE_SHA="$(command -v shasum) -a 256"
else
	echo "$0: neither sha256sum nor shasum is on PATH" >&2
	exit 2
fi
export BASELINE_SHA

# sha_of FILE prints the sha256 of FILE.
sha_of() { $BASELINE_SHA "$1" | cut -d' ' -f1; }

# Python GAPIC renders comments with the pandoc of pypandoc_binary. When that
# one cannot run on this machine (a wrong CPU), the same version that
# scripts/baseline-tools.sh put in BASELINE_PREFIX/pandoc is used instead.
_bundled=$(ls "$BASELINE_PREFIX"/venv-gapic-py/lib/python*/site-packages/pypandoc/files/pandoc 2>/dev/null | head -1)
if [ -n "$_bundled" ] && ! "$_bundled" --version >/dev/null 2>&1 && [ -x "$BASELINE_PREFIX/pandoc/bin/pandoc" ]; then
	export PYPANDOC_PANDOC=$BASELINE_PREFIX/pandoc/bin/pandoc
fi
unset _bundled

# find_tool NAME prints where NAME is on RUN_PATH, or nothing.
find_tool() ( PATH=$RUN_PATH; command -v "$1" 2>/dev/null )

# gapic_program LANG prints the program the plugin starts for LANG's GAPIC.
gapic_program() {
	case $1 in
	go) echo protoc-gen-go_gapic ;;
	python) echo protoc-gen-python_gapic ;;
	typescript) echo protoc-gen-typescript_gapic ;;
	rust) echo librarian ;;
	esac
}

# check_tool NAME fails (status 2, message on stderr) unless NAME resolves
# below BASELINE_PREFIX on RUN_PATH. A tool from the host would make the
# baseline depend on the machine it was taken on.
check_tool() {
	local p
	p=$(find_tool "$1")
	case $p in
	"$BASELINE_PREFIX"/*) return 0 ;;
	"") echo "$0: $1 is not in $BASELINE_PREFIX (PATH while running: $RUN_PATH)" >&2 ;;
	*) echo "$0: $1 resolves to $p, outside $BASELINE_PREFIX" >&2 ;;
	esac
	return 2
}

# normalise reads stdin and writes it with the temporary paths of a run
# replaced, so a stored error does not depend on where it ran.
normalise() {
	local t=${TMPDIR:-/nonexistent} k=${KILN:-/nonexistent}
	sed -E -e "s#$WORK/(run|rep[0-9]+)#<TMP>#g" | sed -e "s|$k|<KILN>|g" -e "s|${k#/private}|<KILN>|g" -e "s|$WORK|<TMP>|g" -e "s|${WORK#/private}|<TMP>|g" \
		-e "s|$ROOT|<ROOT>|g" -e "s|$BASELINE_PREFIX|<PREFIX>|g" \
		-e "s|${t%/}/|<TMPDIR>/|g" \
		-e "s|/private${HOME:-/nonexistent}|<HOME>|g" -e "s|${HOME:-/nonexistent}|<HOME>|g" |
		sed -E -e 's#/private(<(TMP|TMPDIR|ROOT|PREFIX|KILN)>)#\1#g' \
			-e 's|(/private)?/var/folders/[^/]+/[^/]+/T/|<TMPDIR>/|g' \
			-e 's|protoc-gen-sdk-rust-[A-Za-z0-9]+|protoc-gen-sdk-rust-XXXX|g'
}

# files DIR lists the files below DIR, sorted, relative to it.
files() { (cd "$1" 2>/dev/null && find . -type f | sed 's|^\./||' | LC_ALL=C sort); }

# set_status N keeps the worst status of the run: 2 (refused) beats 1 (differs).
set_status() { [ "$status" -ge "$1" ] || status=$1; }
