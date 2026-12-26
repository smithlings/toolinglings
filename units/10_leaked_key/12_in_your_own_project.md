# In your own project

**Get the tool.** gitleaks is one program for all languages.
[Its page](https://github.com/gitleaks/gitleaks#installing) names
`brew install gitleaks` for macOS. For all systems there are
[releases](https://github.com/gitleaks/gitleaks/releases) with checksums. We
tried 8.30.1. If the project has pre-commit already, which is written in
Python, this in `.pre-commit-config.yaml` is enough, and nobody installs
gitleaks by hand:

```
repos:
  - repo: https://github.com/gitleaks/gitleaks
    rev: v8.30.1
    hooks:
      - id: gitleaks
```

After cloning, each one types `pre-commit install` once. The first run took
two minutes here, because it builds the program.

**The smallest thing that works** needs no file at all:

```
gitleaks git --staged --no-banner     before a commit, for example in a hook
gitleaks git --no-banner              the whole history, on the server
```

**See it work.** In an empty repository, write a line such as
`API_KEY=dummy-` with 20 mixed letters and digits behind it into a file, and
`git add` it. The first command has to end with 1. Commit it, delete it,
commit again: the second one has to end with 1, too.

**What stays silent**

- A clone with only the newest commit. The second command then says "1 commits
  scanned", "no leaks found", and ends with 0, although the key is one commit
  behind. In GitHub Actions, write `fetch-depth: 0` below `actions/checkout`,
  and read the number of commits once.
- A `.gitleaks.toml` without `useDefault = true`, as you have seen.
- A colleague who has not installed the hook. So the server has to look, too.

**Get rid of it:** delete the lines above, and `.gitleaks.toml` and
`.gitleaksignore` if you have them. `pre-commit uninstall` takes out its hook.

**If it ever finds a real one,** you know the order: first the key.

(Tried on Linux in an empty repository: pre-commit 4.7.0, both commands, and
the short clone. `brew` and GitHub Actions were not tried.)
