#!/bin/sh
# A page of an earlier commit must not be there any more.
rm -rf public
go run . >/dev/null 2>&1
test -f public/index.html || exit 125
if grep -rq 'form.html#trial' public; then
	exit 0
fi
exit 1
