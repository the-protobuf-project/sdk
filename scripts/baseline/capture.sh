# shellcheck shell=bash disable=SC2034
# Sourced by scripts/diff-baseline.sh: capture a baseline that is not there yet.

# capture_dir LABEL DEST RUN... copies a capture to DEST, a baseline that does
# not exist yet: the files of the first RUN. A file whose bytes differ in
# another RUN is kept in each distinct content: the first as NAME, the others
# as NAME.alt2, NAME.alt3, ... It refuses (status 2) to write into a DEST that
# holds a file.
capture_dir() {
	local label=$1 dest=$2 r f n s k alts=0 stored vs fl
	shift 2
	if [ -n "$(find "$dest" -type f -print -quit 2>/dev/null)" ]; then
		echo "REFUSED $label: $dest exists; capture only creates a baseline that is not there"
		set_status 2
		return 0
	fi
	rm -rf "$dest"
	mkdir -p "$dest"
	cp -R "$1/." "$dest/"
	for r in "${@:2}"; do
		slurp fl list_files "$r" || return 1
		while IFS= read -r f; do
			[ -n "$f" ] || continue
			if [ ! -f "$dest/$f" ]; then
				mkdir -p "$dest/$(dirname "$f")"
				cp "$r/$f" "$dest/$f"
				continue
			fi
			s=
			slurp vs variants "$dest" "$f" || return 1
			while IFS= read -r stored; do
				cmp -s "$stored" "$r/$f" && { s=1; break; }
			done <<<"$vs"
			[ -n "$s" ] && continue
			k=2
			while [ -f "$dest/$f.alt$k" ]; do k=$((k + 1)); done
			cp "$r/$f" "$dest/$f.alt$k"
			alts=$((alts + 1))
		done <<<"$fl"
	done
	echo "captured $label ($(files "$1" | wc -l | tr -d ' ') files, $alts variants)"
}
