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
# "...Node.js on" / "# PATH (CONTRIBUTING.md)." becomes the baseline's pair, and
# in scripts/build.mjs the five-line stub of google-auth-library becomes the
# baseline's one line (fold_buildmjs).
# In a .pb.go file both sides fold the protoc line of the header (fold_protoc)
# unless FOLD_PROTOC is 0 (scripts/same-output.sh sets it: both sides come from
# the plugin there).
fold() {
	local nb tab
	nb=$(printf '\302\240')
	tab=$(printf '\t')
	case $(basename "$1") in
	CONTRIBUTING.md) if [ $# -gt 1 ] && [ "${FOLD_OUT:-1}" != 0 ]; then body "$1" | fold_contributing; else body "$1"; fi ;;
	build.mjs) if [ $# -gt 1 ] && [ "${FOLD_OUT:-1}" != 0 ]; then body "$1" | fold_buildmjs; else body "$1"; fi ;;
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

# fold_buildmjs puts back the baseline's one-line stub of google-auth-library in
# scripts/build.mjs: the plugin's comment line and the three lines that export
# Compute, PassThroughClient and DEFAULT_UNIVERSE, read as one exact block. Any
# other text stays as it is, so another edit of the stub is still a DIFF.
fold_buildmjs() {
	local new old
	IFS= read -r -d '' new <<'EOF' || :
          // google-gax also reads Compute, PassThroughClient and DEFAULT_UNIVERSE (its universe-domain check).
          contents: 'export class GoogleAuth { constructor() { throw new Error("google-auth-library is not part of the browser build"); } }\n' +
            'export class Compute {}\n' +
            'export class PassThroughClient {}\n' +
            "export const DEFAULT_UNIVERSE = 'googleapis.com';",
EOF
	IFS= read -r -d '' old <<'EOF' || :
          contents: 'export class GoogleAuth { constructor() { throw new Error("google-auth-library is not part of the browser build"); } }',
EOF
	NEW=$new OLD=$old perl -0777 -pe 'BEGIN { ($n, $o) = @ENV{qw(NEW OLD)} } s/\Q$n\E/$o/'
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
# A file it could not compare is an ERROR line, never ok and never DIFF.
compare_dirs() {
	local tmp rc
	tmp=$(mktemp -d "$WORK/cmp.XXXXXX") || {
		echo "ERROR   $1: cannot make a directory under $WORK"
		return 1
	}
	compare_dirs_in "$1" "$2" "$3" "$tmp"
	rc=$?
	rm -rf "$tmp"
	return "$rc"
}

compare_dirs_in() {
	local label=$1 want=$2 got=$3 tmp=$4 f v bad=0 same trouble n rc fl vs
	if [ -f "$want/UNSTABLE" ]; then
		n=$(head -n 1 "$want/UNSTABLE" | tr -d ' ')
		case $n in '' | *[!0-9]*) echo "DIFF    $label: UNSTABLE does not start with a number"; return 1 ;; esac
		if [ ! -f "$got/ERROR.txt" ]; then
			echo "MISSING $label: ERROR.txt is in the baseline but not written"
			return 1
		fi
		diff_folded "$tmp" "$label" ERROR.txt "$want/ERROR.txt" "$got/ERROR.txt" "$tmp/diff" "$n"
		rc=$?
		[ "$rc" = 2 ] && return 1
		if [ "$rc" = 0 ]; then
			echo "unstable $label (first $n lines compared)"
			return 0
		fi
		echo "DIFF    $label: ERROR.txt (first $n lines)"
		cat "$tmp/diff"
		return 1
	fi
	slurp fl union_files "$want" "$got" || {
		echo "ERROR   $label: cannot list the files of $want and $got"
		return 1
	}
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
			trouble=
			slurp vs variants "$want" "$f"
			while IFS= read -r v; do
				diff_folded "$tmp" "$label" "$f" "$v" "$got/$f" "$tmp/diff" "" out
				rc=$?
				[ "$rc" = 0 ] && { same=1; break; }
				[ "$rc" = 2 ] && { trouble=1; break; }
				[ "$v" = "$want/$f" ] && cp "$tmp/diff" "$tmp/diff.first"
			done <<<"$vs"
			if [ -n "$trouble" ]; then
				bad=1
			elif [ -z "$same" ]; then
				echo "DIFF    $label: $f"
				cat "$tmp/diff.first"
				bad=1
			fi
		fi
	done <<<"$fl"
	[ "$bad" = 0 ] && echo "ok      $label"
	return "$bad"
}
