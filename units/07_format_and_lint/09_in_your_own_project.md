# In your own project

Without our `setup`. Tried in empty projects on Linux, on 25 December 2026.

**TypeScript, with Biome 2.6.12**
([its own page](https://biomejs.dev/guides/getting-started/)):

```
npm install --save-dev --save-exact @biomejs/biome@2.6.12
npm pkg set scripts.lint="biome check src"
```

The smallest `biome.json` that works. The recommended rules are on without
being named:

```json
{ "linter": { "rules": { "nursery": { "noFloatingPromises": "error" } } } }
```

`npm run lint` looks at the format and at the mistakes, and changes nothing. On
the first day it is red for nearly every file, because Biome uses tabs unless
you tell it otherwise. This repairs the files, and you commit that alone:

```
npx --no -- biome check --write src
```

Afterwards, a colleague only types `npm ci`. The version stands in the
lockfile. If another formatter is at work in the project, take one of the two
out. A hook that uses Biome is on the last page of `08_hooks`.

**Go, with golangci-lint 2.16.0**
([its own page](https://golangci-lint.run/docs/welcome/install/local/)). This
runs a script from their page and puts the program into `bin`:

```
curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b ./bin v2.16.0
```

The smallest `.golangci.yml`, with the usual rules and the format:

```yaml
version: "2"
formatters:
  enable: [gofmt]
```

`./bin/golangci-lint run ./...` looks at both. Write `bin/` into `.gitignore`,
and the `curl` line into the README: a colleague has to type it, too. For
Windows, their page names other ways.

**See it fail once.** Throw an answer away, such as `os.Remove("x")` in Go or
an async function without `await`. Look for the message and for a 1 from
`echo $?`. Then do the same with two spaces too many.

**What stays silent:**

- In the run in which `biome check --write` tidies a file, Biome 2.6.12 says
  nothing about a forgotten `await` in it. So type `npm run lint` after it.
- Biome 2.6.12 saw a forgotten `await` before our own functions, a package and
  `fetch`. It did not see it before `writeFile` from `node:fs/promises`. So try
  it with the calls that matter to you.
- golangci-lint skips a folder with a `go.mod` of its own. Run it there again.

**To get rid of it:** `npm uninstall @biomejs/biome`, or delete `bin`. Then the
settings file, the script, and the comments in the code that speak to the tool.
