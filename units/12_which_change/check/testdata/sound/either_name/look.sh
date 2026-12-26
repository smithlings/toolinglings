rm -rf public
go run . || exit 125
cat public/lessons.html public/courses.html 2>/dev/null | grep -q 'href="form.html#trial"'
