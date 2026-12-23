# shellcheck shell=bash disable=SC2034
# Sourced by scripts/diff-baseline.sh: which cases there are, and how one is
# laid out for protoc.
#
# A case NAME is one of
#   cases/NAME, python/acme, typescript/acme, rust/acme, gapic/resource-definition
#       the cases the tests run, in testdata/ of the repository;
#   NAME       protoc-gen-sdk/testdata/NAME;
#   _refusals/NAME   protoc-gen-sdk/testdata/_refusals/NAME, where an error is
#       the expected result.
# A case directory holds proto/ and sdk.yaml, or a "source" file naming the
# directory (relative to the repository) whose proto/ and sdk.yaml it uses
# (its own sdk.yaml wins); imports/ (protos that can be imported, not
# generated); refs/MODULE/ (a module read from an image, as references=).
# A case directory may hold "params": one line, the whole plugin parameter,
# with {CONFIG} replaced by the staged sdk.yaml and {REFS} by the images
# (colon-separated). Such a case runs once, in the mode "params", not the nine.
# The baseline of NAME and MODE is protoc-gen-sdk/testdata/_baseline/NAME/MODE/.

SDK_TD=$ROOT/protoc-gen-sdk/testdata
LEGACY="cases/acme cases/acme-grpc cases/acme-types cases/acme-streaming python/acme typescript/acme rust/acme gapic/resource-definition"
MODES="ir go-off go-gapic python-off python-gapic typescript-off typescript-gapic rust-off rust-gapic"

# case_modes NAME prints the modes NAME runs in.
case_modes() {
	local d
	d=$(case_dir "$1") || return 1
	if [ -f "$d/params" ]; then echo params; else echo "$MODES"; fi
}

# case_dir NAME prints the directory of NAME, if it is one.
case_dir() {
	local d
	for d in "$SDK_TD/$1" "$ROOT/testdata/$1"; do
		if [ -d "$d" ] && { [ -d "$d/proto" ] || [ -f "$d/source" ]; }; then
			echo "$d"
			return 0
		fi
	done
	return 1
}

# resolve_case WORD prints the name WORD stands for: the name itself, else
# cases/WORD (acme is cases/acme).
resolve_case() {
	case_dir "$1" >/dev/null && { echo "$1"; return 0; }
	case_dir "cases/$1" >/dev/null && { echo "cases/$1"; return 0; }
	return 1
}

# list_cases prints every case name: the existing ones, the new ones, then
# the refusals.
list_cases() {
	local n d
	for n in $LEGACY; do case_dir "$n" >/dev/null && echo "$n"; done
	for d in "$SDK_TD"/*/; do
		d=${d%/}
		n=${d##*/}
		case $n in _*) continue ;; esac
		if [ -d "$d/proto" ] && [ -f "$d/sdk.yaml" ]; then
			echo "$n"
		else
			echo "$0: skipping $d: it needs proto/ and sdk.yaml" >&2
		fi
	done
	for d in "$SDK_TD"/_refusals/*/; do
		d=${d%/}
		[ -d "$d/proto" ] && [ -f "$d/sdk.yaml" ] && echo "_refusals/${d##*/}"
	done
}

# stage_case NAME DIR copies a case into DIR (proto/, imports/, sdk.yaml) and
# builds the images of refs/ into DIR/images/MODULE.binpb. It sets
# STAGE_REFS to the references= value (images, colon-separated, by module name).
stage_case() {
	local name=$1 st=$2 d src cfg m img inc mp f refs=
	d=$(case_dir "$name") || return 1
	src=$d
	[ -f "$d/source" ] && src=$ROOT/$(head -n 1 "$d/source" | tr -d '\r')
	rm -rf "$st"
	mkdir -p "$st/images"
	cp -RL "$src/proto" "$st/proto" || return 1
	cfg=$d/sdk.yaml
	[ -f "$cfg" ] || cfg=$src/sdk.yaml
	cp "$cfg" "$st/sdk.yaml" || return 1
	[ -f "$d/params" ] && { head -n 1 "$d/params" | tr -d '\r' >"$st/params" || return 1; }
	[ -d "$d/imports" ] && cp -RL "$d/imports" "$st/imports"
	for m in "$d"/refs/*/; do
		[ -d "$m" ] || continue
		m=${m%/}
		img=$st/images/${m##*/}.binpb
		inc=(-I "$m")
		[ -d "$d/imports" ] && inc+=(-I "$d/imports")
		inc+=(-I "$BASELINE_PREFIX/include")
		mp=()
		while IFS= read -r f; do mp+=("$f"); done < <(cd "$m" && find . -name '*.proto' | sed 's|^\./||' | LC_ALL=C sort)
		(cd "$m" && "$PROTOC" "${inc[@]}" --include_imports --include_source_info \
			--descriptor_set_out="$img" "${mp[@]}") ||
			{ echo "$0: cannot build the image of $m" >&2; return 1; }
		refs=${refs:+$refs:}$img
	done
	STAGE_REFS=$refs
}
