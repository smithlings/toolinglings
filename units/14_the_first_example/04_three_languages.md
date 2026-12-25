# How the three languages do it

Read the one of your track. The others show that the same thing can look quite
different.

**Go.** A function with the name `ExampleNext`, in a file that ends in
`_test.go`, belongs to the documentation of `Next`. It prints something, and a
comment at its end begins with `// Output:`. `go test` runs it and compares.
`go doc -ex Next` shows that it is there, and the page on pkg.go.dev shows it
whole. [Testable Examples in Go](https://go.dev/blog/examples)

**Python.** In the text of a function, a line with `>>>` is an example, and the
line after it is the answer. `doctest` comes with Python and runs them.
[doctest](https://docs.python.org/3/library/doctest.html)

**TypeScript.** Node has nothing for it. (Deno has: `deno test --doc`.)
TypeDoc makes the page and can put a file into it:
`{@includeCode ./some_file.ts}` in the comment shows that file on the page.
Node can run such a file. Put it in place of the whole `@example`. Below that
tag, TypeDoc shows the words `{@includeCode ...}` and not the file.

[includeCode](https://typedoc.org/documents/Tags.__include_.html)

For TypeScript you need TypeDoc. This fetches it into the folder `.tools`, and
asks first:

```
go run ./cmd/toolinglings setup 14_the_first_example typescript
```

TypeDoc 0.28 wants TypeScript 6.0 or older, and npm refuses to install it next
to TypeScript 7. That is why it gets a folder of its own here. Such a thing can
be done in a real project too, and it is one more thing to look after.

Each of the three has a way to look as if it checked the example, although it
does not. You will want to see your check turn red once. Change the day in the
example, and look at the number at the end with `echo $?`.
