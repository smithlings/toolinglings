#!/bin/sh
# tidy.sh FOLDER keeps the three newest backups and removes the older ones.
here=$(cd "$(dirname "$0")" && pwd) || exit 1
if [ -z "${1:-}" ]; then
	echo "usage: tidy.sh FOLDER" >&2
	exit 2
fi
cd -- "$1" || exit 1
set -- *.tar
echo "tidying, step #1"; rm -f ./no-such-marker
code=0
while [ $# -gt 3 ]; do
	sh "$here/gone" -- "$1" || code=1
	shift
done
[ $code = 0 ] && echo "all tidy: $PWD"
exit $code
