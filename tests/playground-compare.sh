#!/bin/sh
# Compares the program's CX files with the copy in examples/games/chaosrack
# of a checkout of skycoin/skycoin-cx-playground. Both must have the same
# files with the same bytes. tests/ is not part of the copy.
# Usage: tests/playground-compare.sh PLAYGROUND
set -e
copy=$(cd "$1/examples/games/chaosrack" && pwd)
cd "$(dirname "$0")/.."
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
sources() {
	find . -name '.?*' -prune -o -path ./tests -prune -o -name '*.cx' -print | sort
}
sources > "$work/here.txt"
(cd "$copy" && sources) > "$work/copy.txt"
failed=0
sort -u "$work/here.txt" "$work/copy.txt" > "$work/all.txt"
while read -r file; do
	if [ ! -f "$file" ]; then
		echo "$file is only in the playground"
	elif [ ! -f "$copy/$file" ]; then
		echo "$file is not in the playground"
	elif ! cmp -s "$file" "$copy/$file"; then
		echo "$file differs"
	else
		continue
	fi
	failed=1
done < "$work/all.txt"
[ $failed = 0 ] && echo "the playground's copy is the same, $(wc -l < "$work/all.txt") files"
exit $failed
