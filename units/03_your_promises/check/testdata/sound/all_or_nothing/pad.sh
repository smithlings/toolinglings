#!/bin/sh
# Reads everything first. Prints nothing if one line is bad.
awk '
	!/^[0-9]+$/ || length($0) > 8 { printf "line %d: \"%s\" is no member number\n", NR, $0 | "cat >&2"; bad = 1; next }
	{ lines[++n] = substr("00000000", length($0) + 1) $0 }
	END { if (bad) exit 1; for (i = 1; i <= n; i++) print lines[i] }
'
