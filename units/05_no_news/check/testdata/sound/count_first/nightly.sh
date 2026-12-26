#!/bin/bash
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
cd "$1"
pages=0 found=0
while IFS= read -r -d '' file; do
	pages=$((pages + 1))
	code=0
	grep -H 'test@shop\.example' "$file" || code=$?
	case $code in
	0) found=$((found + 1)) ;;
	1) ;;
	*) exit "$code" ;;
	esac
done < <(find site -type f -print0)
prices=$(awk NF prices.txt | wc -l)
sh "$here/prices.sh" prices.txt | tee last-night.txt
echo "$pages pages, $found with the test address, $((prices)) prices"
((pages > 0 && prices > 0 && found == 0))
