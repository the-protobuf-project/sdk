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

# fold FILE [out] prints body FILE, and for ERROR.txt and STDERR.txt (and their
# .altN) also folds "proto:" + U+00A0 into "proto:" + space: protobuf-go picks
# one of the two by a hash of the binary, so it is not a difference.
# With a second argument (FILE is what the plugin wrote, not the baseline; and
# FOLD_OUT is not 0, scripts/same-output.sh sets it to 0) it
# also folds the lines the plugin now adds, the maintainer agreed to exactly
# these, back to the baseline's text: in CONTRIBUTING.md the line
# "brew install --cask the-protobuf-project/tap/kiln@VERSION" directly above
# the "go install ...protoc-gen-sdk@..." line is dropped; in generate.sh
# "# Needs buf, kiln, " becomes "# Needs buf, ", and the TypeScript pair
# "...Node.js on" / "# PATH (CONTRIBUTING.md)." becomes the baseline's pair.
# In a .pb.go file both sides fold the protoc line of the header (fold_protoc)
# unless FOLD_PROTOC is 0 (scripts/same-output.sh sets it: both sides come from
# the plugin there).
fold() {
	local nb tab
	nb=$(printf '\302\240')
	tab=$(printf '\t')
	case $(basename "$1") in
	CONTRIBUTING.md) if [ $# -gt 1 ] && [ "${FOLD_OUT:-1}" != 0 ]; then body "$1" | fold_contributing; else body "$1"; fi ;;
	generate.sh) if [ $# -gt 1 ] && [ "${FOLD_OUT:-1}" != 0 ]; then body "$1" | fold_generate; else body "$1"; fi ;;
	*.pb.go) if [ "${FOLD_PROTOC:-1}" != 0 ]; then body "$1" | fold_protoc; else body "$1"; fi ;;
	ERROR.txt* | STDERR.txt*) body "$1" | LC_ALL=C sed "s/proto:$nb/proto: /g" ;;
	# cargo writes Cargo.lock from the crates.io index of the day: the digest of
	# that input is left out (the line stays).
	REQUESTS*) body "$1" | LC_ALL=C sed "s/^\(librarian${tab}[0-9][0-9]*${tab}input${tab}Cargo\.lock${tab}\).*/\1/" ;;
	*) body "$1" ;;
	esac
}

# fold_contributing drops the kiln brew line when the next line is the plugin's
# go install; any other brew line stays.
fold_contributing() {
	awk '{
		if (held != "") {
			if ($0 ~ /^go install github\.com\/the-protobuf-project\/sdk\/plugin\/cmd\/protoc-gen-sdk@/) held = ""
			else print held
			held = ""
		}
		if ($0 ~ /^brew install --cask the-protobuf-project\/tap\/kiln@[0-9][0-9A-Za-z.+-]*$/) { held = $0; next }
		print
	}
	END { if (held != "") print held }'
}

# fold_generate puts back the baseline's header lines (the first "# Needs buf,
# kiln, " line only).
fold_generate() {
	awk 'BEGIN { ts1 = "# Needs buf, kiln, protoc-gen-sdk, protoc-gen-typescript_gapic and Node.js on" }
	{
		if (held != "") {
			if ($0 == "# PATH (CONTRIBUTING.md).") {
				print "# Needs buf, protoc-gen-sdk, protoc-gen-typescript_gapic and Node.js on PATH"
				print "# (CONTRIBUTING.md)."
			} else { print held; print }
			held = ""; next
		}
		if (!done && $0 == ts1) { held = $0; done = 1; next }
		if (!done && index($0, "# Needs buf, kiln, ") == 1) { sub(/kiln, /, ""); done = 1 }
		print
	}
	END { if (held != "") print held }'
}

# fold_protoc gives the protoc line of a .pb.go header (within the first 10
# lines) one spelling, "(unknown)": the baseline was made under protoc 37.0 and
# says "v7.37.0", the plugin clears compiler_version. Both sides go through it.
fold_protoc() {
	awk 'NR <= 10 && /^\/\/[ \t]+protoc[ \t]+(v[0-9.]+|\(unknown\))$/ { print "// \tprotoc        (unknown)"; next } { print }'
}

# variants WANTDIR FILE prints FILE and its stored variants FILE.alt2,
# FILE.alt3, ... (those that exist in WANTDIR), one per line.
variants() {
	local n=2
	echo "$1/$2"
	while [ -f "$1/$2.alt$n" ]; do echo "$1/$2.alt$n"; n=$((n + 1)); done
}

# is_alt WANTDIR FILE succeeds when FILE is NAME.altN and NAME is in WANTDIR.
is_alt() {
	case $2 in *.alt[0-9]*) [ -f "$1/${2%.alt*}" ] ;; *) return 1 ;; esac
}

# compare_dirs LABEL WANT GOT reports EXTRA, MISSING and DIFF between the
# baseline WANT and the capture GOT, below the file header. A file whose
# output differs between runs has variants (NAME, NAME.alt2, ...; see
# capture_dir): GOT may equal any of them. It returns 1 when it reported any.
compare_dirs() {
	local label=$1 want=$2 got=$3 f v bad=0 same n
	if [ -f "$want/UNSTABLE" ]; then
		n=$(head -n 1 "$want/UNSTABLE" | tr -d ' ')
		case $n in '' | *[!0-9]*) echo "DIFF    $label: UNSTABLE does not start with a number"; return 1 ;; esac
		if [ ! -f "$got/ERROR.txt" ]; then
			echo "MISSING $label: ERROR.txt is in the baseline but not written"
			return 1
		fi
		if diff -u --label "baseline/ERROR.txt" --label "output/ERROR.txt" <(fold "$want/ERROR.txt" | head -n "$n") <(fold "$got/ERROR.txt" | head -n "$n") >"$WORK/diff"; then
			echo "unstable $label (first $n lines compared)"
			return 0
		fi
		echo "DIFF    $label: ERROR.txt (first $n lines)"
		cat "$WORK/diff"
		return 1
	fi
	while IFS= read -r f; do
		[ -n "$f" ] || continue
		is_alt "$want" "$f" && continue
		if [ ! -f "$want/$f" ]; then
			echo "EXTRA   $label: $f is written but not in the baseline"
			bad=1
		elif [ ! -f "$got/$f" ]; then
			echo "MISSING $label: $f is in the baseline but not written"
			bad=1
		else
			same=
			while IFS= read -r v; do
				diff -u --label "baseline/$f" --label "output/$f" <(fold "$v") <(fold "$got/$f" out) >"$WORK/diff" && { same=1; break; }
				[ "$v" = "$want/$f" ] && cp "$WORK/diff" "$WORK/diff.first"
			done < <(variants "$want" "$f")
			if [ -z "$same" ]; then
				echo "DIFF    $label: $f"
				cat "$WORK/diff.first"
				bad=1
			fi
		fi
	done < <(printf '%s\n%s\n' "$(files "$want")" "$(files "$got")" | LC_ALL=C sort -u)
	[ "$bad" = 0 ] && echo "ok      $label"
	return "$bad"
}

# capture_dir LABEL DEST RUN... copies a capture to DEST, a baseline that does
# not exist yet: the files of the first RUN. A file whose bytes differ in
# another RUN is kept in each distinct content: the first as NAME, the others
# as NAME.alt2, NAME.alt3, ... It refuses (status 2) to write into a DEST that
# holds a file.
capture_dir() {
	local label=$1 dest=$2 r f n s k alts=0 stored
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
		while IFS= read -r f; do
			[ -n "$f" ] || continue
			if [ ! -f "$dest/$f" ]; then
				mkdir -p "$dest/$(dirname "$f")"
				cp "$r/$f" "$dest/$f"
				continue
			fi
			s=
			while IFS= read -r stored; do
				cmp -s "$stored" "$r/$f" && { s=1; break; }
			done < <(variants "$dest" "$f")
			[ -n "$s" ] && continue
			k=2
			while [ -f "$dest/$f.alt$k" ]; do k=$((k + 1)); done
			cp "$r/$f" "$dest/$f.alt$k"
			alts=$((alts + 1))
		done < <(files "$r")
	done
	echo "captured $label ($(files "$1" | wc -l | tr -d ' ') files, $alts variants)"
}
