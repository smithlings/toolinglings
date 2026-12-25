#!/bin/sh
# prices.sh FILE prints each line whose price has not two digits after the
# point. It ends with 0 if all are right, with 1 if one is wrong, and with
# another number if it could not do its work.
if [ ! -r "$1" ]; then
	echo "prices.sh: cannot read '$1'" >&2
	exit 2
fi
awk '
	NF && $NF !~ /^[0-9]+\.[0-9][0-9]$/ { print "wrong price: " $0; wrong++ }
	NF { all++ }
	END { print all + 0 " prices, " wrong + 0 " wrong"; exit wrong > 0 }
' "$1"
