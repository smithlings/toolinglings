#!/bin/bash
# nightly.sh FOLDER looks at the shop each night. If it ends with a code that
# is not 0, the server sends a mail to Ilse.

set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
cd "$1"

# No page may show the address that we use for tests.
if grep -rq 'test@shop\.example' site; then
	echo "the test address is in a page"
	exit 1
fi

# Each price has two digits after the point.
sh "$here/prices.sh" prices.txt | tee last-night.txt

echo "nightly: all good"
