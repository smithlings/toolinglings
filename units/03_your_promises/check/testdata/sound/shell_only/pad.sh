#!/bin/sh
code=0
while IFS= read -r number || [ -n "$number" ]; do
	case $number in
	'') ;;
	*[!0-9]* | ?????????*)
		printf 'not a member number: %s\n' "$number" >&2
		code=1
		;;
	*)
		while [ ${#number} -lt 8 ]; do number=0$number; done
		printf '%s\n' "$number"
		;;
	esac
done
exit $code
