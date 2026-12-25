# Invalid Date

A tool library lends drills and ladders. Sanne looks after the server. Karim
has written the app for the phone. They have met once. On Monday he writes:

> Since your update on Friday, my app says "Please bring it back on Invalid
> Date". I have changed nothing. People ask me whether they may keep the
> drill.

He built the app from a file that Sanne sent him in spring. The file says
which addresses the server has, what one can send, and what comes back. Such
a file is written in a format called OpenAPI, and programs can read it too.

Your copy is in `work/13_openapi`. The server is small and written in Go. You
do not need to know Go: you will change one or two words in it. Go there and
do what the app does, borrow a drill:

```
$ go run . ask POST /loans '{"tool":1,"member":"Ida"}'
201 {"id":1,"tool":1,"back_on":"2027-06-14"}
```

This is the name that the file promises:

```
$ grep -c '"back"' openapi.json
2
$ grep -c '"back_on"' openapi.json
0
```

On Friday somebody found `back_on` clearer than `back`. The tests of the
server were changed with it, and they are green. The app looks for `back`,
finds nothing, and makes a date out of that.

Also taught in: Golings 21_ecosystem/11_openapi_from_routes, Golings
27_beyond_rest/04_old_client, typescriptlings
23_ecosystem/05_openapi_from_routes, typescriptlings
31_beyond_rest/07_contract_changes. There you write the program that makes such
a file, or change a format. Here you have one, and nobody watches it.
