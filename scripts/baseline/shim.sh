#!/bin/bash
# A GAPIC program's stand-in, copied by scripts/baseline/run.sh to a directory
# of its own under the name of the program it stands for. The plugin starts it
# instead of the real one (the gapic= parameter names it); it writes down what
# the plugin sent, then runs the real program, found on BASELINE_REAL_PATH,
# with the same arguments and input.
#
# One file per call in BASELINE_REQ_DIR, NAME.N.log, tab separated:
#   protoc-gen-*  NAME  N  BYTES  SHA256   (stdin, a CodeGeneratorRequest)
#   librarian     NAME  N  argv   ARGUMENTS
#                 NAME  N  input  PATH  SHA256   (every file it can read,
#                                                  except its output)
set -u
name=$(basename "$0")
req=${BASELINE_REQ_DIR:?BASELINE_REQ_DIR is not set}
real=
old_ifs=$IFS
IFS=:
for d in $BASELINE_REAL_PATH; do
	if [ -f "$d/$name" ] && [ -x "$d/$name" ]; then
		real=$d/$name
		break
	fi
done
IFS=$old_ifs
if [ -z "$real" ]; then
	echo "$name: no such program on $BASELINE_REAL_PATH" >&2
	exit 127
fi

# The call number, taken under a lock.
until mkdir "$req/.lock" 2>/dev/null; do sleep 0.05; done
n=$(( $(cat "$req/$name.count" 2>/dev/null || echo 0) + 1 ))
echo "$n" >"$req/$name.count"
rmdir "$req/.lock"
log=$req/$name.$n.log

# hash_of FILE: the sha256 of FILE. In a text file the directory the plugin
# made for the run (this program's working directory, named at random) is
# written <CWD> first: it is the only thing in librarian's input that the
# run's own temporary name changes.
cwd=$(pwd -P)
hash_of() {
	if grep -Iq . "$1"; then
		LC_ALL=C sed -e "s|$cwd|<CWD>|g" -e "s|${cwd#/private}|<CWD>|g" "$1" >"$req/hash.$$"
		$BASELINE_SHA "$req/hash.$$" | cut -d' ' -f1
		rm -f "$req/hash.$$"
	else
		$BASELINE_SHA "$1" | cut -d' ' -f1
	fi
}

if [ "$name" = librarian ]; then
	{
		printf '%s\t%s\targv\t%s\n' "$name" "$n" "$(printf '%s' "$*" | LC_ALL=C sed -e "s|$cwd|<CWD>|g" -e "s|${cwd#/private}|<CWD>|g")"
		find . -type f ! -path './gapic/*' ! -path './target/*' ! -path './bin/*' ! -path './.git/*' |
			sed 's|^\./||' | LC_ALL=C sort | while IFS= read -r f; do
			printf '%s\t%s\tinput\t%s\t%s\n' "$name" "$n" "$f" "$(hash_of "$f")"
		done
	} >"$log"
	exec "$real" "$@"
fi

in=$req/$name.$n.in
cat >"$in"
size=$(wc -c <"$in" | tr -d ' ')
printf '%s\t%s\t%s\t%s\n' "$name" "$n" "$size" "$($BASELINE_SHA "$in" | cut -d' ' -f1)" >"$log"
exec "$real" "$@" <"$in"
