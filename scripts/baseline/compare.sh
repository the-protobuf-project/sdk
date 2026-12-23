# shellcheck shell=bash disable=SC2034
# Sourced by scripts/diff-baseline.sh: compare a capture with a baseline.

# body FILE prints FILE without its header: the leading comment run, when the
# first line has "Code generated" and starts a // or # comment, a block
# comment or an HTML one. A file with no such header is printed whole.
body() {
	awk 'NR == 1 && /Code generated/ {
			if ($0 ~ /^\/\//) { mode = "line"; lead = "//" }
			else if ($0 ~ /^#/) { mode = "line"; lead = "#" }
			else if ($0 ~ /^\/\*/) { mode = "block"; end = "*/" }
			else if ($0 ~ /^<!--/) { mode = "block"; end = "-->" }
		}
		mode == "block" { if (index($0, end)) mode = ""; next }
		mode == "line" { if (index($0, lead) == 1) next; mode = "" }
		{ print }' "$1"
}

# compare_dirs LABEL WANT GOT reports EXTRA, MISSING and DIFF between the
# baseline WANT and the capture GOT, below the file header. It returns 1
# when it reported any.
compare_dirs() {
	local label=$1 want=$2 got=$3 f bad=0
	while IFS= read -r f; do
		[ -n "$f" ] || continue
		if [ ! -f "$want/$f" ]; then
			echo "EXTRA   $label: $f is written but not in the baseline"
			bad=1
		elif [ ! -f "$got/$f" ]; then
			echo "MISSING $label: $f is in the baseline but not written"
			bad=1
		elif ! diff -u --label "baseline/$f" --label "output/$f" <(body "$want/$f") <(body "$got/$f") >"$WORK/diff"; then
			echo "DIFF    $label: $f"
			cat "$WORK/diff"
			bad=1
		fi
	done < <(printf '%s\n%s\n' "$(files "$want")" "$(files "$got")" | LC_ALL=C sort -u)
	[ "$bad" = 0 ] && echo "ok      $label"
	return "$bad"
}

# capture_dir LABEL GOT DEST copies a capture to DEST, a baseline that does not
# exist yet. It refuses (status 2) to write into a DEST that holds a file.
capture_dir() {
	local label=$1 got=$2 dest=$3
	if [ -n "$(find "$dest" -type f -print -quit 2>/dev/null)" ]; then
		echo "REFUSED $label: $dest exists; capture only creates a baseline that is not there"
		set_status 2
		return 0
	fi
	rm -rf "$dest"
	mkdir -p "$dest"
	cp -R "$got/." "$dest/"
	echo "captured $label ($(files "$got" | wc -l | tr -d ' ') files)"
}
