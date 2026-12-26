# shellcheck shell=bash
# Sourced by scripts/diff-baseline.sh and scripts/same-output.sh: helpers that
# do not read a silent failure as an answer. A process substitution can fail
# under load (its /dev/fd path), and the loop or the diff it feeds then reads
# nothing or fails; here every producer is run to completion, its status is
# checked, and its output goes through a variable or a file.

# slurp VAR CMD [ARG...] runs CMD (a function or a program, pipefail on) and
# stores its output in VAR. It prints an ERROR line on stderr and returns 1
# when CMD fails.
slurp() {
	local __v=$1 __o
	shift
	__o=$(
		set -o pipefail
		"$@"
	) || {
		echo "ERROR   cannot run: $*" >&2
		return 1
	}
	printf -v "$__v" '%s' "$__o"
}

# list_files DIR is files DIR, except that a DIR that does not exist is empty.
list_files() {
	[ -d "$1" ] || return 0
	(cd "$1" && find . -type f | sed 's|^\./||' | LC_ALL=C sort)
}

# proto_list DIR lists the .proto files below DIR, sorted, relative to it.
proto_list() {
	(cd "$1" && find . -name '*.proto' | sed 's|^\./||' | LC_ALL=C sort)
}

# union_files WANT GOT lists the files of both directories, once each, sorted.
union_files() {
	local a b
	slurp a list_files "$1" && slurp b list_files "$2" || return 1
	printf '%s\n%s\n' "$a" "$b" | LC_ALL=C sort -u
}

# fold_to OUT FILE [out] writes fold FILE [out] to the file OUT.
fold_to() {
	local o=$1
	shift
	(
		set -o pipefail
		fold "$@"
	) >"$o" || {
		echo "ERROR   cannot fold $1"
		return 1
	}
}

# diff_folded TMP LABEL NAME WANT GOT DIFF [N [out]] writes both sides, folded
# (the first N lines of each when N is given; "out" folds GOT as the plugin's
# output), to files in the directory TMP and diffs the files. The unified diff
# goes to the file DIFF. It returns 0 when they are the same, 1 when they
# differ, and 2, after an ERROR line that names NAME, when it could not tell.
diff_folded() {
	local label=$2 name=$3 out=$6 n=${7:-} o=${8:-} rc a=$1/want.$$ b=$1/got.$$
	if ! fold_to "$a" "$4" || ! fold_to "$b" "$5" ${o:+"$o"}; then
		echo "ERROR   $label: $name: cannot read it to compare"
		return 2
	fi
	if [ -n "$n" ]; then
		if ! head -n "$n" "$a" >"$a.n" || ! head -n "$n" "$b" >"$b.n"; then
			echo "ERROR   $label: $name: cannot cut it to compare"
			return 2
		fi
		a=$a.n
		b=$b.n
	fi
	diff -u --label "baseline/$name" --label "output/$name" "$a" "$b" >"$out"
	rc=$?
	if [ "$rc" -gt 1 ]; then
		echo "ERROR   $label: $name: diff failed (status $rc) on $a and $b"
		return 2
	fi
	return "$rc"
}
