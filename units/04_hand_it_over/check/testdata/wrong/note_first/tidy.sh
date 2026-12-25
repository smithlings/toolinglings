#!/bin/sh
here=$(cd "$(dirname "$0")" && pwd) || exit 1
[ -d "${1:-}" ] || { echo "usage: tidy.sh FOLDER" >&2; exit 2; }
cd -- "$1" || exit 1
set -- *.tar
for newest; do :; done
[ "$newest" = "$(cat last-time 2>/dev/null)" ] && exit 0
echo "$newest" >last-time
code=0
while [ $# -gt 3 ]; do
	sh "$here/gone" -- "$1" || code=1
	shift
done
exit $code
