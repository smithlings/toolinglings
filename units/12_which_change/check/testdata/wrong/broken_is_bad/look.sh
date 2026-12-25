rm -rf public
go run . && grep -rq 'form.html#trial' public
