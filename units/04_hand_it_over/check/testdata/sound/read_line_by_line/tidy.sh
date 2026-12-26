#!/bin/bash
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
folder=${1:?which folder?}
[ -d "$folder" ] || { echo "$folder is not a folder" >&2; exit 1; }
cd "$folder"
shopt -s nullglob
backups=(*.tar)
count=${#backups[@]}
for ((i = 0; i < count - 3; i++)); do
	sh "$here/gone" "./${backups[i]}"
done
echo "all tidy"
