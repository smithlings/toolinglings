# Make it

What has to be true at the end:

1. Karim's app works again, without an update on 200 phones. It finds the day
   in the field `back`.
2. `checks.txt` has two commands, `drift` and `breaking`. In a real project
   they would be two steps of the build.
3. `drift` refuses when the server and `openapi.json` differ, whichever of the
   two was changed. When they agree, it says nothing.
4. `breaking` compares `openapi.json` with `released.json`. It lets the
   harmless changes from part 3 pass and refuses the others.
5. Both only look. They change no file.
6. `released.json` stays as it is. It is a copy of what Karim has, and you
   cannot change his copy.

The names on the wire stand in `types.go`, behind `json:`. If you want to keep
the clearer name too, you may. There is more than one good answer.

A test in Go is a good `drift` too, in a file that ends with `_test.go`. The
check runs it with a server of ours, so let it use only `describe()`.

Try each command on something bad before you trust it. Change a name in
`types.go`, look at the number at the end, and change it back.

```
go run ./cmd/toolinglings check 13_openapi
```
