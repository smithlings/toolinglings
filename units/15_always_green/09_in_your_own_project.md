# In your own project

One file is enough: `.github/workflows/check.yml`, in the top folder of the
repository. In any other folder GitHub does not see it, and says nothing.

**TypeScript, with npm.** `lint`, `types` and `test` are scripts in your
`package.json`, for example `"types": "tsc --noEmit"`. Take out the lines that
you do not have yet. `package-lock.json` has to be committed.

```yaml
name: check
on:
  push:
    branches: [main]
  pull_request:
permissions:
  contents: read
jobs:
  check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-node@v7
        with:
          node-version: 24
      - run: npm ci
      - run: npm run lint
      - run: npm run types
      - run: npm test
```

**Go.** The same, with other steps:

```yaml
name: check
on:
  push:
    branches: [main]
  pull_request:
permissions:
  contents: read
jobs:
  check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-go@v7
        with:
          go-version-file: go.mod
      - run: test -z "$(gofmt -l .)"
      - run: go vet ./...
      - run: go test ./...
```

**See that it works.** Make a branch, break one test, and open a pull request.
It has to become red, and the log has to name your test. Repair it, and it has
to become green. Only then believe it.

**What stays silent: no tests at all.** `go test ./...` and `node --test` both
end with 0 when they find none, for example because a file has the wrong name.
So look for the number of tests in the log once. (`gofmt -l .` alone also ends
with 0 when it finds something. That is why `test -z` stands in front of it.)

**What a colleague notices:** nothing to install, and a green or red mark at
each pull request. Red stops nobody until a rule for `main` asks for this check.

We checked both files with actionlint and ran their steps on our computer.
**They have never run on GitHub.** Yours will be the first, so look closely.
