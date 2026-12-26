# shellcheck shell=bash disable=SC2034
# Sourced by scripts/diff-baseline.sh: the cases whose behaviour is new.
#
# BASE/NEW_BEHAVIOUR lists, one per line, CASE or CASE/MODE (a case name as in
# cases.sh, a mode of MODES or "params"); "#" starts a comment, which gives the
# reason and the date. For a listed case/mode the compare does not run the
# plugin and does not fail: new_skip prints one line
#   new     CASE/MODE: not compared (NEW_BEHAVIOUR)
# which is counted apart from the "ok" lines. The stored ERROR.txt files stay as
# the record of what the old plugin did. The list must not rot: new_load makes a
# line that names no existing case, or a case/mode with no baseline directory, an
# ERROR (status 1).

NEW_LIST=

# new_load reads BASE/NEW_BEHAVIOUR into NEW_LIST (one "CASE MODE" per line, the
# modes of a whole case spelled out) and checks every entry.
new_load() {
	local f=$BASE/NEW_BEHAVIOUR line w c m bad=0 last
	NEW_LIST=
	[ -f "$f" ] || return 0
	while IFS= read -r line || [ -n "$line" ]; do
		w=${line%%#*}
		w=$(echo "$w" | tr -d ' \t\r')
		[ -n "$w" ] || continue
		last=${w##*/}
		c=$w
		m=
		case " $MODES params " in
		*" $last "*) case_dir "${w%/*}" >/dev/null 2>&1 && [ "$w" != "$last" ] && { c=${w%/*}; m=$last; } ;;
		esac
		if ! case_dir "$c" >/dev/null; then
			echo "ERROR   NEW_BEHAVIOUR: $w names no existing case"
			bad=1
			continue
		fi
		for last in ${m:-$(case_modes "$c")}; do
			if [ -d "$BASE/$c/$last" ]; then
				NEW_LIST="$NEW_LIST$c $last
"
			else
				echo "ERROR   NEW_BEHAVIOUR: $c/$last has no baseline directory"
				bad=1
			fi
		done
	done <"$f"
	return $bad
}

# new_skip CASE MODE succeeds, after printing the "new" line, when the pair is listed.
new_skip() {
	case "
$NEW_LIST" in
	*"
$1 $2
"*) echo "new     $1/$2: not compared (NEW_BEHAVIOUR)"; return 0 ;;
	esac
	return 1
}
