#!/bin/sh
here=$(cd "$(dirname "$0")" && pwd)
if [ ! -d "$1" ]; then
	echo "which folder?" >&2
	exit 2
fi
cd "$1" || exit 1
for file in $(ls -r *.tar | tail -n +4); do
	sh "$here/gone" $file
done
echo "all tidy"
