# In your own project

**Get the tool.** From git-cliff's pages for
[npm](https://git-cliff.org/docs/installation/npm) and
[Python](https://git-cliff.org/docs/installation/pypi), with the version that we
tried:

```
npm install --save-dev git-cliff@2.14.2       then npx --no -- git-cliff
pip install git-cliff==2.14.2                 then git-cliff
```

With Go or another language, take the program from its
[releases](https://github.com/orhun/git-cliff/releases), or `brew install
git-cliff` on macOS. Only the person who makes a release needs it. Nobody else
has to do anything after cloning.

**The smallest file that works,** `cliff.toml`:

```
[git]
protect_breaking_commits = true
commit_parsers = [
  { field = "breaking", pattern = "true", group = "You have to do something" },
  { message = "^feat", group = "New" },
  { message = "^fix", group = "Repaired" },
  { message = ".*", skip = true },
]
```

The look of the notes is git-cliff's own as long as there is no `[changelog]`.

**See it work.** Take a branch that you throw away, and commit one of each
kind: `feat: a`, `chore: b`, `chore!: c`, and `d` without a type. Then type
`git-cliff --unreleased`. `a` and `c` have to be there. For a release:

```
git-cliff --tag v1.0.0 --output CHANGELOG.md
```

**What stays silent**

- `d` is left out. You only get a warning with a number, "1 commit(s) were
  skipped". So the messages need a check, as a hook or on the server.
- On a server, the clone often has only the newest commit. Then the notes have
  one line, and git-cliff ends with 0. In GitHub Actions, write
  `fetch-depth: 0` below `actions/checkout`.

**Get rid of it:** delete `cliff.toml` and the package. `CHANGELOG.md` stays a
normal text that anybody can go on writing.

(Tried on Linux in an empty repository, with npm. The line for pip is from the
manual.)
