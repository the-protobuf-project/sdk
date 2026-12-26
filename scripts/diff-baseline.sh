#!/usr/bin/env bash
# diff-baseline.sh PLUGIN [CASE [MODE]]
#
# Runs the protoc plugin binary PLUGIN under protoc on every case in every mode
# and compares what it writes with protoc-gen-sdk/testdata/_baseline/CASE/MODE/,
# below the file header. A difference, a missing file or an extra file is
# printed (EXTRA, MISSING, DIFF) and makes the exit status 1. Use it to hold
# the kiln port to the output of the old plugin.
#
# Cases (see scripts/baseline/cases.sh): the ones the tests run (cases/acme,
# cases/acme-grpc, cases/acme-types, cases/acme-streaming, python/acme,
# typescript/acme, rust/acme, gapic/resource-definition), each directory
# protoc-gen-sdk/testdata/NAME with proto/ and sdk.yaml (and imports/,
# refs/MODULE/), and protoc-gen-sdk/testdata/_refusals/NAME, where an error
# is the expected result. CASE is such a name; "acme" stands for cases/acme.
#
# A case with a file "params" (one line: the whole plugin parameter, {CONFIG}
# replaced by the staged sdk.yaml, {REFS} by the images, colon-separated) runs
# once, in the mode "params", not in the nine below; its baseline is
# _baseline/CASE/params/.
#
# Modes: ir (lang=ir, ir.json), then for go, python, typescript and rust
# LANG-off (gapic=off) and LANG-gapic (the real GAPIC program, behind a stand-in
# that writes what the plugin sent it to REQUESTS: program, call, bytes,
# sha256; for librarian its arguments and the sha256 of each input file).
# A _refusals/ case records an error, so it is not run in every mode like the
# others: with GOLDEN_FROM=capture each mode is run once; a mode that writes no
# ERROR.txt prints "noerror CASE/MODE" and is neither repeated nor stored, one
# with ERROR.txt is repeated REPEAT times and stored. When comparing, only the
# modes that have a baseline directory run; a case with none is NOBASE (status
# 1). A case with a "params" file keeps its single mode, "params".
# A mode directory may hold a file UNSTABLE: its first line is a number N, the
# rest the reason (capture never writes it). Compare then checks only the first
# N lines of ERROR.txt, ignores every other file and every .altN, and prints
# "unstable CASE/MODE (first N lines compared)" instead of "ok"; a difference
# in those lines is a DIFF (status 1).
# NEW_BEHAVIOUR (in BASELINE_DIR) lists cases/modes not compared: scripts/baseline/newbeh.sh.
# Compare folds "proto:" + U+00A0 (bytes C2 A0) into "proto:" + space in
# ERROR.txt and STDERR.txt (and .altN, UNSTABLE lines) on both sides: errors of
# google.golang.org/protobuf use either, chosen by a hash of the running binary
# (internal/detrand), so one source built twice can print both. Only the
# comparison folds; the stored baseline and what capture writes keep the bytes.
# A plugin error is ERROR.txt, never a skipped case; its warnings are STDERR.txt.
#
# protoc runs with the .proto files of proto/ sorted by path, and -I proto/,
# imports/ and BASELINE_PREFIX/include. A case's refs/MODULE is built into an
# image (--include_imports --include_source_info) and given as references=.
#
# Environment:
#   BASELINE_PREFIX  where protoc's includes, the GAPIC programs and the
#                    formatters are. While running, PATH is its bin, its
#                    toolchain/bin, /usr/bin and /bin; a GAPIC program that
#                    resolves outside it stops the run (status 2).
#   PROTOC           the protoc to run (default: BASELINE_PREFIX/toolchain/bin/protoc)
#   GOLDEN_FROM      "capture": write the baseline of what has none yet,
#                    instead of comparing. It never overwrites: a MODE with a
#                    file prints REFUSED and the status is 2. With REPEAT>1 a file
#                    whose bytes differ between runs is stored as NAME (the
#                    first) and NAME.alt2, NAME.alt3, ... (each other distinct
#                    content); compare accepts any of them.
#   BASELINE_DIR     the baselines (default: protoc-gen-sdk/testdata/_baseline)
#   OUT              write captures to OUT/CASE/MODE instead (for trials)
#   REPEAT           N: run each case and mode N times in fresh directories and
#                    write, to REPORT, the files whose bytes differ between runs
#                    (status 1). A run is never skipped, nor a difference left out.
#   REPORT           that file (default: OUT/repeat-report.txt, else WORK/..)
#   CASES            a file with one case name per line, used instead of the full
#                    list when no CASE argument is given (blank lines and lines
#                    starting with # are ignored); lets several copies run side
#                    by side on parts of the list, each with its own WORK
#   WORK             where runs happen (default: a directory of TMPDIR, kept
#                    stable so paths in a request do not change between runs;
#                    set it to run two at once)
set -u
here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)
ROOT=$(cd "$here/.." && pwd -P)
LIB=$here/baseline
BASE=${BASELINE_DIR:-$ROOT/protoc-gen-sdk/testdata/_baseline}

if [ $# -lt 1 ] || [ $# -gt 3 ]; then
	echo "usage: $0 PLUGIN [CASE [MODE]]" >&2
	exit 2
fi
# shellcheck source=/dev/null
for f in env safe cases run compare capture repeat newbeh; do . "$LIB/$f.sh"; done
[ -x "$1" ] && [ -f "$1" ] || { echo "$0: $1 is not an executable file" >&2; exit 2; }
PLUGIN=$(cd "$(dirname "$1")" && pwd -P)/$(basename "$1")
export PLUGIN
new_load || exit 1
want_case=${2:-}
want_mode=${3:-}
REPEAT=${REPEAT:-1}
case $REPEAT in '' | *[!0-9]* | 0) echo "$0: REPEAT=$REPEAT is not a number above 0" >&2; exit 2 ;; esac

PROTOC=${PROTOC:-$BASELINE_PREFIX/toolchain/bin/protoc}
[ -x "$PROTOC" ] || { echo "$0: $PROTOC is not executable; run scripts/baseline-tools.sh or set PROTOC" >&2; exit 2; }
[ -d "$BASELINE_PREFIX/include" ] || { echo "$0: $BASELINE_PREFIX/include is not a directory" >&2; exit 2; }

if [ -z "${WORK:-}" ]; then
	WORK=${TMPDIR:-/tmp}/diff-baseline-$(id -u)
	rm -rf "$WORK"
	mkdir -p "$WORK"
	trap 'rm -rf "$WORK"' EXIT
fi
mkdir -p "$WORK"
WORK=$(cd "$WORK" && pwd -P)
[ -n "${OUT:-}" ] && { mkdir -p "$OUT" && OUT=$(cd "$OUT" && pwd -P); }
REPORT=${REPORT:-${OUT:-$WORK}/repeat-report.txt}

if [ -n "$want_case" ]; then
	cases=$(resolve_case "$want_case") || { echo "$0: no such case: $want_case" >&2; exit 2; }
elif [ -n "${CASES:-}" ]; then
	[ -f "$CASES" ] || { echo "$0: CASES=$CASES is not a file" >&2; exit 2; }
	cases=
	while IFS= read -r w; do
		case $w in '' | '#'*) continue ;; esac
		n=$(resolve_case "$w") || { echo "$0: no such case in CASES: $w" >&2; exit 2; }
		cases="$cases$n
"
	done <"$CASES"
else
	cases=$(list_cases)
fi
# shellcheck disable=SC2153
if [ -n "$want_mode" ]; then
	case " $MODES params " in *" $want_mode "*) ;; *) echo "$0: no such mode: $want_mode (one of $MODES params)" >&2; exit 2 ;; esac
fi
for m in ${want_mode:-$MODES}; do
	[ "$m" = ir ] || [ "$m" = params ] && continue
	case $m in *-gapic) check_tool "$(gapic_program "${m%%-*}")" || exit 2 ;; esac
done

status=0
[ "$REPEAT" -gt 1 ] && : >"$REPORT"
dest=${OUT:-$BASE}
for c in $cases; do
	modes=$(case_modes "$c")
	if [ -n "$want_mode" ]; then
		case " $modes " in *" $want_mode "*) modes=$want_mode ;; *) continue ;; esac
	fi
	refusal=
	case $c in _refusals/*) refusal=1 ;; esac
	if [ -n "$refusal" ] && [ "${GOLDEN_FROM:-}" != capture ]; then
		have=
		for mode in $modes; do [ -d "$BASE/$c/$mode" ] && have="$have $mode"; done
		if [ -z "$have" ]; then
			echo "NOBASE  $c: no baseline"
			[ -n "${OUT:-}" ] || set_status 1
			continue
		fi
		modes=$have
	fi
	tags=run
	t=2
	while [ "$t" -le "$REPEAT" ]; do tags="$tags rep$t"; t=$((t + 1)); done
	for tag in $tags; do
		stage_case "$c" "$WORK/$tag/stage/$c" || { echo "FAIL $c: cannot stage the case"; set_status 1; continue 2; }
		echo "$STAGE_REFS" >"$WORK/$tag/stage/$c.refs"
	done
	for mode in $modes; do
		new_skip "$c" "$mode" && continue
		runs=
		noerror=
		for tag in $tags; do
			STAGE_REFS=$(cat "$WORK/$tag/stage/$c.refs")
			out=$WORK/$tag/out/$c/$mode
			run_mode "$c" "$mode" "$WORK/$tag/stage/$c" "$out" "$tag"
			runs="$runs $out"
			# a refusal records the error only
			[ -n "$refusal" ] && [ -f "$out/ERROR.txt" ] && find "$out" -mindepth 1 ! -name 'ERROR.txt' -delete
			if [ "$tag" = run ] && [ -n "$refusal" ] && [ "${GOLDEN_FROM:-}" = capture ] && [ ! -f "$out/ERROR.txt" ]; then
				noerror=1
				break
			fi
		done
		[ -n "$noerror" ] && { echo "noerror $c/$mode"; continue; }
		# shellcheck disable=SC2086
		[ "$REPEAT" -gt 1 ] && ! repeat_report "$c/$mode" $runs && set_status 1
		out=${runs# }
		out=${out%% *}
		if [ "${GOLDEN_FROM:-}" = capture ]; then
			# shellcheck disable=SC2086
			capture_dir "$c/$mode" "$dest/$c/$mode" $runs
		elif [ -n "${OUT:-}" ]; then
			rm -rf "${OUT:?}/$c/$mode"
			mkdir -p "$OUT/$c/$mode"
			cp -R "$out/." "$OUT/$c/$mode/"
			echo "wrote   $c/$mode to $OUT/$c/$mode"
		fi
		[ "${GOLDEN_FROM:-}" = capture ] && continue
		if [ ! -d "$BASE/$c/$mode" ]; then
			echo "NOBASE  $c/$mode: no baseline"
			[ -n "${OUT:-}" ] || set_status 1
		else
			compare_dirs "$c/$mode" "$BASE/$c/$mode" "$out" || set_status 1
		fi
	done
done
[ "$REPEAT" -gt 1 ] && echo "repeat report: $REPORT"
exit $status
