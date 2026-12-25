rm -rf public
go run . || exit 125
grep -rq '>Book your first lesson</a>' public
