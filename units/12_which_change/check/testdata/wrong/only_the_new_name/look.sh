rm -rf public
go run . || exit 125
grep -q 'form.html#trial' public/courses.html
