# What it does not do

- A linter knows forms. It sees that an answer is thrown away. It does not
  see a wrong price, or that Ben should be offered the blue boat.
- `errcheck` is content with `_ = save(name, boat)`, and the rule in Biome with
  `void save(name, boat)`. Whoever writes that says "I know". Such a line in a
  change is worth a question.
- The first formatting touches every file. Do it in a commit of its own, on a
  day when nobody has a big change open.
- The checks run only where somebody runs them. An editor does it early, a
  hook before a commit, the build for everybody. The build is the one that
  counts, because the others can be left out.

## When it is not worth it

A script that you use for a week needs none of this. A project of one person
gains most from the formatter, because it costs nothing. The linter pays when
several people change the same code, or when you come back after months.

## In other languages

| Language | How it looks | Mistakes with a known form |
| --- | --- | --- |
| Go | `gofmt -d .` | `go vet`, staticcheck, golangci-lint |
| TypeScript | Biome, Prettier | Biome, ESLint |
| Python | `ruff format --check` | `ruff check` |
| Rust | `cargo fmt --check` | `cargo clippy` |

We have tried the commands for Go and Biome in this unit, and the two for
Python on a small file. The others stand here so that you know their names.

## The idea

Let a program decide what does not matter, so that people have time for what
does. Give the program few enough rules that everybody still reads what it
says.
