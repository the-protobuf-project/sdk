#!/usr/bin/env bash
# same-output.sh PLUGIN [CASE]
#
# Proves that the plugin writes the same under three drivers: protoc, buf and
# kiln. For every case that is not a refusal and has no "params" file, in the
# modes ir (lang=ir) and go-off (lang=go,gapic=off), it runs the plugin under
# each driver and compares protoc with buf and protoc with kiln below the file
# header (compare_dirs of scripts/baseline). Prints "same CASE MODE" or
# "DIFFERS CASE MODE DRIVER" and the first lines of the difference; exit
# status 1 on any difference, 2 for a wrong call.
#
# protoc runs as in scripts/diff-baseline.sh. buf runs "buf generate" on a
# workspace of copies: proto/ (the files to generate), imports/ and
# BASELINE_PREFIX/include as modules, so they are imports and are not
# generated; the plugin is a local one, its parameter one opt string, and
# references= (images of refs/MODULE) is an absolute path in that string, the
# same as for protoc. kiln runs "kiln -I proto -I imports -I include
# --emit=sdk=OUT -C sdk.lang=... -C sdk.config=... -C sdk.references=...", the
# plugin found as protoc-gen-sdk on PATH. A run that fails writes ERROR.txt
# (what the driver printed). Only the framing of a refusal by the plugin is
# folded to protoc's "--sdk_out: MESSAGE", in ERROR.txt of buf and kiln: buf's
# first-line prefix "Failure: plugin PLUGIN-PATH: ", kiln's first-line prefix
# "error[kiln::generator-failed]: protoc-gen-sdk: " and its last two lines (an
# empty one, then "1 error"), only if the first line has the prefix. All else
# (the message, other output) must be equal.
# In a difference, "baseline" is protoc's output and "output" the other driver's.
# A file whose bytes vary between runs of the plugin (the baseline stores
# variants, NAME.altN) may differ between two runs; then the drivers are
# the same when each output equals a stored variant.
# kiln prints its own lint warnings on stderr; an extra STDERR.txt that holds
# only those is reported "same (kiln lint on stderr)".
#
# Environment: BASELINE_PREFIX, KILN, WORK as for scripts/diff-baseline.sh.
set -u
here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)
# shellcheck disable=SC2034
ROOT=$(cd "$here/.." && pwd -P)
LIB=$here/baseline
BASE=${BASELINE_DIR:-$ROOT/protoc-gen-sdk/testdata/_baseline}
export FOLD_OUT=0 FOLD_PROTOC=0
status=0
if [ $# -lt 1 ] || [ $# -gt 2 ]; then echo "usage: $0 PLUGIN [CASE]" >&2; exit 2; fi
# shellcheck source=/dev/null
for f in env safe cases run compare; do . "$LIB/$f.sh"; done
[ -x "$1" ] && [ -f "$1" ] || { echo "$0: $1 is not an executable file" >&2; exit 2; }
PLUGIN=$(cd "$(dirname "$1")" && pwd -P)/$(basename "$1")
export PLUGIN
PROTOC=${PROTOC:-$BASELINE_PREFIX/toolchain/bin/protoc}
BUF=${BUF:-$BASELINE_PREFIX/toolchain/bin/buf}
KILN=$(command -v "${KILN:-kiln}" || echo "${KILN:-kiln}") # absolute: run_kiln narrows PATH
for t in "$PROTOC" "$BUF" "$KILN"; do
	command -v "$t" >/dev/null || { echo "$0: $t is not an executable" >&2; exit 2; }
done
export KILN KILN_LINT_CACHE=off KILN_PLUGIN_CACHE=off
[ -n "${WORK:-}" ] || { echo "$0: WORK is not set" >&2; exit 2; }
mkdir -p "$WORK/bin" && WORK=$(cd "$WORK" && pwd -P)
ln -sf "$PLUGIN" "$WORK/bin/protoc-gen-sdk"

# params_of MODE prints the plugin parameter for MODE (without config/references).
params_of() { case $1 in ir) echo "lang=ir" ;; go-off) echo "lang=go,gapic=off" ;; esac; }

# unframe DRIVER: a failed buf or kiln run (stdin) as protoc prints it; see the header.
unframe() {
	awk -v d="$1" 'BEGIN { p = d == "buf" ? "Failure: plugin " ENVIRON["PLUGIN"] ": " : "error[kiln::generator-failed]: protoc-gen-sdk: " }
	{ l[NR] = $0 }
	END { n = NR
		if (index(l[1], p) == 1) { l[1] = "--sdk_out: " substr(l[1], length(p) + 1)
			if (d == "kiln" && n > 1 && l[n] == "1 error" && l[n - 1] == "") n -= 2 }
		for (i = 1; i <= n; i++) print l[i] }'
}

# finish OUT RC DRIVER prints nothing; a failed driver (RC not 0) leaves only ERROR.txt.
finish() {
	if [ "$2" = 0 ]; then
		[ -s "$WORK/stderr" ] && normalise <"$WORK/stderr" >"$1/STDERR.txt"
	else
		rm -rf "$1"; mkdir -p "$1"
		cat "$WORK/stdout" "$WORK/stderr" | unframe "$3" | normalise >"$1/ERROR.txt"
	fi
	return 0
}

# needed STAGE INC DEST copies from INC to DEST the files that the case reaches
# through imports (proto/, then imports/, then INC, as protoc looks them up):
# buf compiles every file of a module, and INC holds files that declare the
# same names (service/v1/service.proto against imports/service/v1/annotations.proto)
# which protoc never loads.
# shellcheck disable=SC2329  # both run through slurp
import_names() { sed -n 's/^import[^"]*"\([^"]*\)".*/\1/p' "$1"; }
# shellcheck disable=SC2329
all_imports() { find "$1" -name '*.proto' -exec cat {} + | sed -n 's/^import[^"]*"\([^"]*\)".*/\1/p'; }
needed() {
	local st=$1 inc=$2 dest=$3 q=() i=0 f g seen=" " il
	mkdir -p "$dest"
	slurp il all_imports "$st/proto" || return 1
	while IFS= read -r f; do [ -n "$f" ] && q+=("$f"); done <<<"$il"
	while [ "$i" -lt "${#q[@]}" ]; do
		f=${q[$i]}; i=$((i + 1))
		case $seen in *" $f "*) continue ;; esac
		seen="$seen$f "
		if [ -f "$st/proto/$f" ]; then g=$st/proto/$f
		elif [ -f "$st/imports/$f" ]; then g=$st/imports/$f
		elif [ -f "$inc/$f" ]; then g=$inc/$f; mkdir -p "$dest/$(dirname "$f")"; cp -L "$g" "$dest/$f"
		else continue; fi
		slurp il import_names "$g" || return 1
		while IFS= read -r g; do [ -n "$g" ] && q+=("$g"); done <<<"$il"
	done
}

# run_buf STAGE MODE OUT: buf generate on a workspace of copies of the case.
run_buf() {
	local st=$1 ws=$1/ws out=$3 p n=0 d
	p="$(params_of "$2"),config=$st/sdk.yaml"
	[ -n "$STAGE_REFS" ] && p="$p,references=$STAGE_REFS"
	rm -rf "$ws" "$out"; mkdir -p "$ws" "$out"
	cp -RL "$st/proto" "$ws/proto"
	{ echo "version: v2"; echo "modules:"; echo "  - path: proto"
	  for d in "$st/imports" "$BASELINE_PREFIX/include"; do
		[ -d "$d" ] || continue
		n=$((n + 1)); echo "  - path: dep$n"
		if [ "$d" = "$st/imports" ]; then cp -RL "$d" "$ws/dep$n"; else needed "$st" "$d" "$ws/dep$n"; fi
	  done; } >"$ws/buf.yaml"
	{ echo "version: v2"; echo "clean: false"; echo "plugins:"
	  echo "  - local: $PLUGIN"; echo "    out: $out"; echo "    strategy: all"
	  echo "    opt: \"$p\""; } >"$ws/buf.gen.yaml"
	(cd "$ws" && PATH=$RUN_PATH "$BUF" generate --template buf.gen.yaml) >"$WORK/stdout" 2>"$WORK/stderr"
	finish "$out" $? buf
}

# run_kiln STAGE MODE OUT: the plugin under kiln.
run_kiln() {
	local st=$1 args=() p ps=()
	IFS=, read -r -a ps <<<"$(params_of "$2")"
	args=(-I "$st/proto")
	[ -d "$st/imports" ] && args+=(-I "$st/imports")
	args+=(-I "$BASELINE_PREFIX/include" --emit=sdk="$3" -C "sdk.config=$st/sdk.yaml")
	for p in "${ps[@]}"; do args+=(-C "sdk.$p"); done
	[ -n "$STAGE_REFS" ] && args+=(-C "sdk.references=$STAGE_REFS")
	rm -rf "$3"; mkdir -p "$3"
	(cd "$st" && PATH="$WORK/bin:/usr/bin:/bin" "$KILN" "${args[@]}" "$st/proto") >"$WORK/stdout" 2>"$WORK/stderr"
	finish "$3" $? kiln
}

# kiln_lint_only OUT: succeeds when STDERR.txt holds only kiln's diagnostics
# (lines of the form warning[...], their source excerpts and a summary).
kiln_lint_only() {
	[ -f "$1/STDERR.txt" ] && ! grep -qvE '^(warning(\[|:)|[[:space:]]*(-->|[0-9]*[[:space:]]*\||=)|(help|note):|[[:space:]]*$|[0-9]+ warnings?)' "$1/STDERR.txt"
}

# one_driver CASE MODE DRIVER prints the verdict of protoc against DRIVER: a
# note (possibly empty) and status 0 when the same, status 1 when it differs.
# For kiln, a STDERR.txt of only lint warnings is set aside first.
one_driver() {
	local c=$1 mode=$2 drv=$3 want=$WORK/protoc/$1/$2 got=$WORK/$3/$1/$2 note='' rc=1
	if [ "$drv" = kiln ] && [ ! -f "$want/STDERR.txt" ] && kiln_lint_only "$got"; then
		mv "$got/STDERR.txt" "$WORK/kiln-stderr.held"
		note="(kiln lint on stderr)"
	fi
	if compare_dirs "$c/$mode" "$want" "$got" >"$WORK/cmp" 2>&1; then
		rc=0
	elif [ -n "$(find "$BASE/$c/$mode" -name '*.alt[0-9]*' -print -quit 2>/dev/null)" ] &&
		FOLD_OUT=1 compare_dirs "$c/$mode" "$BASE/$c/$mode" "$want" >/dev/null 2>&1 &&
		FOLD_OUT=1 compare_dirs "$c/$mode" "$BASE/$c/$mode" "$got" >/dev/null 2>&1; then
		note="${note:+$note }(output varies between runs; each matches a stored variant)"
		rc=0
	fi
	[ -f "$WORK/kiln-stderr.held" ] && mv "$WORK/kiln-stderr.held" "$got/STDERR.txt"
	echo "$note"
	return $rc
}

one_mode() {
	local c=$1 mode=$2 st=$3 bad=0 drv v
	run_mode "$c" "$mode" "$st" "$WORK/protoc/$c/$mode" run
	run_buf "$st" "$mode" "$WORK/buf/$c/$mode"
	run_kiln "$st" "$mode" "$WORK/kiln/$c/$mode"
	local tag=
	for drv in buf kiln; do
		v=$(one_driver "$c" "$mode" "$drv") && { [ -n "$v" ] && tag="$tag $v"; continue; }
		bad=1
		echo "DIFFERS $c $mode $drv"
		head -n "${DIFF_LINES:-12}" "$WORK/cmp" | sed 's/^/    /'
	done
	[ "$bad" = 0 ] && echo "same $c $mode$tag"
	[ "$bad" = 0 ] || status=1
}

if [ $# -eq 2 ]; then
	cases=$(resolve_case "$2") || { echo "$0: no such case: $2" >&2; exit 2; }
else
	cases=$(list_cases 2>/dev/null)
fi
for c in $cases; do
	case $c in _refusals/*) continue ;; esac
	d=$(case_dir "$c") || continue
	[ -f "$d/params" ] && continue
	stage_case "$c" "$WORK/stage/$c" || { echo "FAIL $c: cannot stage the case"; status=1; continue; }
	for mode in ir go-off; do one_mode "$c" "$mode" "$WORK/stage/$c"; done
done
exit $status
