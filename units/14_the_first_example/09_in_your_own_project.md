# In your own project

Without our `setup`. Tried in empty projects on Linux, on 25 December 2026.

**Go** (1.27.5) has it. A file `example_test.go`, and `go test ./...`:

```go
func ExampleDouble() {
	fmt.Println(own.Double(4))
	// Output: 8
}
```

**Python** (3.13.5) has it. In the text of the function stands a line
`>>> double(4)`, and `8` in the line below. Then `python3 -m doctest *.py`.

**TypeScript.** The example is a file, `src/double.example.ts`:

```ts
import assert from "node:assert/strict";
import { double } from "./double.ts";

assert.equal(double(4), 8);
```

The comment of `double` has a line `{@includeCode ./double.example.ts}`. Node
runs it. [TypeDoc](https://typedoc.org/) makes the page. It wants TypeScript 6
or older, so it gets a folder of its own:

```
mkdir -p tools/typedoc
echo '{ "private": true }' > tools/typedoc/package.json
npm install --prefix tools/typedoc --save-exact typedoc@0.28.20 typescript@6.0.3
```

These two go into the `scripts` of your own `package.json`:

```json
"examples": "node --test \"src/**/*.example.ts\"",
"docs": "tools/typedoc/node_modules/.bin/typedoc --out docs src/double.ts"
```

`node_modules` and `docs` belong in `.gitignore`. On that day npm warned about a
part of TypeDoc, `minimatch`. Its advice, `npm audit fix --force`, would put an
old TypeDoc in place of this one.

**See it fail once.** Write 9 for 8. `go test`, `doctest` and
`npm run examples` have to end with 1. `npm run docs` stays green.

**What stays silent: no example at all.** In Go it is a missing `// Output:`,
in Python `>>` for `>>>`, and in TypeScript a wrong file name. All three end
with 0. Go says `[no tests to run]`, if there are no other tests. Node says
`tests 0`. Python says nothing, unless you add `-v`.

**A colleague** needs nothing more for Go and Python. For TypeScript:
`npm ci`, and then `npm ci --prefix tools/typedoc`.

**To get rid of TypeDoc,** delete `tools/typedoc` and the script `docs`. The
examples still run.
