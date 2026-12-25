#!/bin/sh
code=0
while IFS= read -r number || [ -n "$number" ]; do
	case $number in
	'') ;;
	*[!0-9]* | ?????????*) echo "not a member number: $number" >&2; code=1 ;;
	*) printf '%08d\n' "$number" ;;
	esac
done
exit $code
