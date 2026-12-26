# In your own project

**Get the tool.** From [lefthook's page](https://lefthook.dev/install/), with
the version that we tried:

```
npm install --save-dev lefthook@2.3.3                             in Node
go get -tool github.com/evilmartians/lefthook/v2@v2.3.3           in Go
uv add --dev lefthook==2.3.3                                      in Python
```

Then type `npx`, `go tool` or `uv run` before `lefthook`. In Node, npm also
writes a `lefthook.yml` with examples and a hook `prepare-commit-msg` that does
nothing. Both are harmless. Then type this once:

```
npm pkg set scripts.prepare="lefthook install || exit 0"
```

From then on `npm ci` installs the hooks, and a colleague has nothing more to
do after cloning. Without `|| exit 0`, `npm ci` fails where lefthook or Git is
missing: with `--omit=dev` on a server, or in a folder without `.git`.
Everywhere else, each one types `lefthook install` once, so it belongs in the
README.

**If the project has hooks already,** look first: `git config core.hooksPath`.
If that prints a folder, another tool looks after them, and lefthook does not
install itself. Decide for one of the two. A script in `.git/hooks` with the
same name is kept as `pre-commit.old` and does not run any more.

**The smallest file that works,** `lefthook.yml`, in Node with Biome. Install
Biome first, as on the last page of `07_format_and_lint`:

```
pre-commit:
  jobs:
    - glob: "*.ts"
      run: >-
        npx --no -- biome check --write {staged_files} &&
        npx --no -- biome check {staged_files}
      stage_fixed: true
```

The first command repairs, the second one looks again. Then type
`lefthook validate` and `lefthook install`. Take one formatter for the whole
project. Two of them undo each other's work with every commit.

**See it work.** Commit a file with a mistake, in a folder:
`git show HEAD:src/bad.ts` has to show the tidy text. Then commit a call of an
async function without `await`. That one has to be stopped.

**What stays silent.** `glob: "src/**/*.ts"` leaves out `src/bad.ts`. In
lefthook `**` means at least one folder more, so only `src/deep/bad.ts` fits.
All it says is "no matching files", and the commit goes through. Write `"*.ts"`,
which means every folder here. Or put `glob_matcher: doublestar` in the first
line: then `**` means what it means elsewhere, and `"*.ts"` only the top
folder.

`npx --no biome check --write` without the `--` in between keeps `--write` for
npm (11.19), and nothing is tidied. And `biome check --write` alone is not
enough: Biome 2.6.12 says nothing about a missing `await` in the run in which
it tidies that file.

**Without lefthook on the computer,** the hook says "Can't find lefthook in
PATH" and lets the commit through. `assert_lefthook_installed: true` stops it.

**Get rid of it:** `lefthook uninstall`, then delete `lefthook.yml`, the
`prepare` line and the package.

(Tried on Linux, in new repositories, for Node and Go. Not tried: Windows,
where `exit 0` should work too, and macOS. The line for Python is from the
manual.)