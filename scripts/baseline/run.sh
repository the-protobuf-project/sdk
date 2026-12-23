# shellcheck shell=bash disable=SC2034
# Sourced by scripts/diff-baseline.sh: run the plugin on one case in one mode.

# mode_params LANG KIND SHIMDIR prints the part of the plugin parameter that
# names the language and GAPIC: KIND off, or gapic (the stand-in in SHIMDIR).
mode_params() {
	case $2 in
	ir) echo "lang=ir" ;;
	off) echo "lang=$1,gapic=off" ;;
	gapic) echo "lang=$1,gapic=$3/$(gapic_program "$1")" ;;
	esac
}

# collect_requests REQDIR LANG writes REQDIR's logs, in call order, to stdout.
collect_requests() {
	local prog n i
	prog=$(gapic_program "$2")
	n=$(cat "$1/$prog.count" 2>/dev/null || echo 0)
	i=1
	while [ "$i" -le "$n" ]; do
		cat "$1/$prog.$i.log"
		i=$((i + 1))
	done
}

# run_mode NAME MODE STAGE OUT TAG runs PLUGIN on the case staged in STAGE (with
# the references STAGE_REFS) in MODE and leaves what it wrote in OUT, which
# it empties first. A plugin error is OUT/ERROR.txt; its warnings are
# OUT/STDERR.txt; with real GAPIC, what the plugin sent to GAPIC is
# OUT/REQUESTS. It returns 0 whatever the plugin did.
run_mode() {
	local name=$1 mode=$2 st=$3 out=$4 tag=$5 lang kind params shim req f
	local protos=() inc=()
	lang=${mode%%-*}
	kind=${mode#*-}
	rm -rf "$out"
	mkdir -p "$out"
	shim=$WORK/$tag/shims/$name/$mode
	req=$WORK/$tag/requests/$name/$mode
	rm -rf "$shim" "$req"
	mkdir -p "$shim" "$req"
	if [ "$mode" != params ] && [ "$kind" = gapic ]; then
		cp "$LIB/shim.sh" "$shim/$(gapic_program "$lang")"
		chmod +x "$shim/$(gapic_program "$lang")"
	fi
	if [ "$mode" = params ]; then
		params=$(cat "$st/params")
		params=${params//\{CONFIG\}/$st/sdk.yaml}
		params=${params//\{REFS\}/$STAGE_REFS}
	else
		params="$(mode_params "$lang" "$kind" "$shim"),config=$st/sdk.yaml"
		[ -n "$STAGE_REFS" ] && params="$params,references=$STAGE_REFS"
	fi
	while IFS= read -r f; do protos+=("$f"); done < <(cd "$st/proto" && find . -name '*.proto' | sed 's|^\./||' | LC_ALL=C sort)
	inc=(-I "$st/proto")
	[ -d "$st/imports" ] && inc+=(-I "$st/imports")
	inc+=(-I "$BASELINE_PREFIX/include")
	if (cd "$st" && PATH=$RUN_PATH BASELINE_REQ_DIR=$req BASELINE_REAL_PATH=$RUN_PATH \
		"$PROTOC" "${inc[@]}" --plugin=protoc-gen-sdk="$PLUGIN" "--sdk_opt=$params" \
		"--sdk_out=$out" "${protos[@]}") 2>"$WORK/stderr"; then
		[ -s "$WORK/stderr" ] && normalise <"$WORK/stderr" >"$out/STDERR.txt"
	else
		rm -rf "$out"
		mkdir -p "$out"
		normalise <"$WORK/stderr" >"$out/ERROR.txt"
	fi
	if [ "$mode" != params ] && [ "$kind" = gapic ]; then
		collect_requests "$req" "$lang" | normalise >"$WORK/requests"
		[ -s "$WORK/requests" ] && cp "$WORK/requests" "$out/REQUESTS"
	fi
	return 0
}
