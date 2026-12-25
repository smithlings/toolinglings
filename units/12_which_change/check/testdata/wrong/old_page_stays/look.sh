go run . || exit 125
grep -q 'href="form.html#trial"' public/lessons.html public/courses.html
