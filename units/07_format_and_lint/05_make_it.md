# Make it

If you have no linter for your language, this fetches one into the folder
`.tools`. It asks first:

```
go run ./cmd/toolinglings setup 07_format_and_lint go
go run ./cmd/toolinglings setup 07_format_and_lint typescript
```

The tools are golangci-lint for Go and Biome for TypeScript. `gofmt` and
`go vet` came with Go. If you have others and know them, use them, and read
below what has to be true.

At its end, `setup` prints a line with `export PATH`. Type it once, and the
terminal finds the tool by its name. `checks.txt` does not need that.
Type `biome` and not `npx biome`. The package is called `@biomejs/biome`, and it
is not in this folder. So npx would take another program, which is also called
biome.

## Run what is there

Somebody turned on a linter last spring. Its rules are in `.golangci.yml` or in
`biome.json`, and nobody has looked at it since. Run it once and count: how
many of its lines are about something that can go wrong on a Saturday?

## What has to be true at the end

1. `checks.txt` has two commands, `format` and `lint`. In a real project they
   would stand in the scripts of `package.json` or in the steps of the build.
2. `format` refuses a file that looks different from the others.
3. `lint` refuses code that throws away the answer of `save`, in every file.
4. Both say nothing about code that is correct. The check tries your settings
   on our version of the program too. Correct there are: numbers in a price
   list, printing to the screen, and a return with no empty line before it.
5. Both only look. A check that changes files is green, and what you commit is
   not what it has seen.
6. Your own code passes both, and Ben is not told that he has the boat.

You may repair the code in any way that you like. One line in `desk` throws
an answer away and is right to do so: it only counts visitors. Tell the linter
in the code that this is on purpose, so that the rule can stay on.

Where to look: golangci-lint has
[a list of its linters](https://golangci-lint.run/docs/linters/), and Biome has
[a list of its rules](https://biomejs.dev/linter/javascript/rules/). In Biome
the rule is not among the recommended ones. It is in the group `nursery`,
which is for rules that may still change, and its name has "Promise" in it.

Try `lint` before you repair the desk, and look at the number at the end too,
not only at the text. `echo $?` shows it, and a build looks at nothing else.

Then:

```
go run ./cmd/toolinglings check 07_format_and_lint go
go run ./cmd/toolinglings check 07_format_and_lint typescript
```
