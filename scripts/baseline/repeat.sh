# shellcheck shell=bash disable=SC2034
# Sourced by scripts/diff-baseline.sh: REPEAT=N, the run-to-run differences.

# repeat_files DIR... lists the files of every DIR, once each, sorted.
repeat_files() {
	local d
	for d in "$@"; do list_files "$d" || return 1; done | LC_ALL=C sort -u
}

# repeat_report LABEL DIR... appends to REPORT the files whose bytes are not the
# same in every one of the runs DIR..., and returns 1 when there is one. A
# file that is in some runs only counts. Nothing is left out: the files
# the run writes itself (ERROR.txt, STDERR.txt, REQUESTS) count too.
repeat_report() {
	local label=$1 d f s line bad=0 first second fl
	shift
	slurp fl repeat_files "$@" || return 1
	while IFS= read -r f; do
		[ -n "$f" ] || continue
		line=
		first=
		second=
		for d in "$@"; do
			if [ -f "$d/$f" ]; then
				s=$(sha_of "$d/$f")
			else
				s=absent
			fi
			line="$line ${s:0:12}"
			if [ -z "$first" ]; then
				first=$s
				first_dir=$d
			elif [ "$s" != "$first" ] && [ -z "$second" ]; then
				second=$s
				second_dir=$d
			fi
		done
		[ -n "$second" ] || continue
		bad=1
		echo "NONDET  $label: $f:$line" | tee -a "$REPORT"
		if [ -f "$first_dir/$f" ] && [ -f "$second_dir/$f" ] && grep -Iq . "$first_dir/$f"; then
			diff -u --label "run 1/$f" --label "other run/$f" "$first_dir/$f" "$second_dir/$f" | head -n 20 | tee -a "$REPORT"
		fi
	done <<<"$fl"
	return "$bad"
}
