#!/bin/sh
# tidy.sh FOLDER keeps the three newest backups and removes the older ones.
# Yusuf, for our server. Has run every night for two years.

here=$(cd "$(dirname "$0")" && pwd)
folder=$1

cd "$folder" || exit 1

# If there is no new backup since last time, there is nothing to do.
newest=$(ls *.tar | tail -n 1)
if [ "$newest" = "$(cat "$here/last-time" 2>/dev/null)" ]; then
	exit 0
fi
echo "$newest" >"$here/last-time"

for file in $(ls -r *.tar | tail -n +4); do
	sh "$here/gone" "$file"
done

echo "all tidy"
