#!/bin/bash
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
cd "$1"
pages=$(find site -type f | wc -l)
((pages > 0)) || { echo "no pages"; exit 1; }
if grep -rqs 'test@shop\.example' site; then
	echo "the test address is in a page"
	exit 1
fi
sh "$here/prices.sh" prices.txt | tee last-night.txt
if grep -q '^0 prices' last-night.txt; then exit 1; fi
echo "all good, $((pages)) pages"
