#!/bin/sh
here=$(cd "$(dirname "$0")" && pwd) || exit 1
[ -d "${1:-}" ] || { echo "there is no folder '${1:-}'" >&2; exit 1; }
cd "$1" || exit 1
note=./.tidying
if [ -e "$note" ] && [ "$(cat "$note")" = begun ]; then
	echo "the last run in $1 did not finish. Look at it, then empty $note" >&2
	exit 1
fi
echo begun >"$note"
ls | grep '\.tar$' | sort -r | tail -n +4 | {
	code=0
	while IFS= read -r file; do
		sh "$here/gone" "./$file" || code=1
	done
	exit $code
}
code=$?
echo finished >"$note"
exit $code
