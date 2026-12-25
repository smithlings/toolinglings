# For authors. This gives the unit away

## What the learner asks next time

"What does this check hide, by saying so much?" It comes back with alerts, log
lines and test output that nobody reads any more.

## When the tool is not worth it

Part 8 says it: a script for a week. For one person the formatter alone.

## What the check accepts and refuses

It runs the two commands from checks.txt, never reads the settings, and tries
them on code of ours: well formatted, with spaces, with the answer of `save`
thrown away in `desk` and in another file. Then it runs the learner's program.

Sound, Go: the standard rules with `gofmt -d`, `errcheck` alone with `test
-z`, golangci-lint for both jobs. Sound, TypeScript: the recommended rules and
one more, one rule alone with `biome check` as the format check. Also
`errcheck` that wants a reason for each `_ =`. Wrong: `gofmt -l`, only `go
vet`, only the recommended rules of Biome, a rule that is only a warning or
only "on", a check that repairs, the file left out, and the rule about numbers
kept.

It would accept any other tool that behaves like this. ESLint and staticcheck
were not tried.

## What was tried, and what was not

Tried on Linux: golangci-lint 2.16.0, Biome 2.6.12, Go 1.27.5, Node 26.15.1.
Not tried: macOS, Windows, `setup` from an empty folder on a computer with no
Go module cache, an editor. No learner has gone through it yet.

Part 9: all commands were run in empty projects on Linux on 2026-12-25, with
the settings as printed, once right and once wrong. Biome 2.6.12 did not report
`writeFile` from `node:fs/promises` without `await`, with and without
`@types/node`. `npm uninstall` was run too.

npx without `--no`, in a folder without the package, fetched `biome` 0.3.3, a
program for environment variables. That is where the warning comes from. `--no`
does not help for long: npm 11.21.3 refuses to fetch it, but once it lies in the
cache of npx, `npx --no -- biome` starts it too.

The badly formatted files are made by `build`, because the tests of the
course want all Go files formatted.

## What is invented

The club, Mia, Jonas, Ida, Ben, all remarks and prices. The answer in part 7
was written by an AI.

## Sources and when they were checked

Opened on 2026-12-25:

- `biome explain noFloatingPromises`, version 2.6.12: group nursery, default
  severity info, not in the recommended rules.
- The list of linters of golangci-lint and the list of rules of Biome, linked
  in part 5.
- [no-floating-promises](https://typescript-eslint.io/rules/no-floating-promises/)
  of typescript-eslint: read, not tried.
- [Biome, getting started](https://biomejs.dev/guides/getting-started/) and
  [golangci-lint, local installation](https://golangci-lint.run/docs/welcome/install/local/),
  for part 9.
- Checksums: golangci-lint-2.16.0-checksums.txt of the release; Biome through
  the lockfile in npm/.

That Rust and Prettier have the commands in the table is general knowledge and
was not tried.
