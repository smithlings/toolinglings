#!/bin/sh
here=$(cd "$(dirname "$0")" && pwd)
stop() { echo "nightly: $*" >&2; exit 1; }
cd "$1" || stop "no folder '$1'"

pages=$(find site -type f | wc -l) || stop "cannot count the pages"
[ "$pages" -gt 0 ] || stop "there are no pages in site"
grep -r 'test@shop\.example' site
case $? in
0) stop "the test address is in a page" ;;
1) ;;
*) stop "could not search the pages" ;;
esac

sh "$here/prices.sh" prices.txt >last-night.txt || { cat last-night.txt; stop "the prices"; }
grep -q '^0 prices' last-night.txt && stop "there are no prices"
echo "nightly: all good, $((pages)) pages, $(cat last-night.txt)"
