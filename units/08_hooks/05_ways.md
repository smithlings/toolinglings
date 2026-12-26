# Ways, with their price

**No hook.** Editors can tidy a file when it is saved, and the server can
check what arrives. Then nobody waits, and nothing has to be installed after a
clone. The price: you hear about it minutes later, and every editor has to be
set up.

**A script in `.git/hooks`.** No tool. But that folder is not part of any
commit, so each of the four has to copy the script. Or you keep it in a folder
of the repository and everybody types `git config core.hooksPath hooks` once.
The script has to deal with staged files and with names like `North Pier.txt`
itself.

**A tool that looks after hooks.** It knows which files are staged, puts aside
what is not, and brings it back. Somebody has to keep it up to date, and here
too everybody installs it once. Three of them, and who has them in their
repository, seen on 25 December 2026:

- [pre-commit](https://pre-commit.com), written in Python:
  [CPython](https://github.com/python/cpython/blob/main/.pre-commit-config.yaml),
  [Django](https://github.com/django/django/blob/main/.pre-commit-config.yaml)
- [lint-staged](https://github.com/lint-staged/lint-staged) and a small
  starter, for Node:
  [Vite](https://github.com/vitejs/vite/blob/main/package.json),
  [Vue](https://github.com/vuejs/core/blob/main/package.json)
- [lefthook](https://lefthook.dev), one program, for any language:
  [n8n](https://github.com/n8n-io/n8n/blob/master/lefthook.yml),
  [Discourse](https://github.com/discourse/discourse/blob/main/lefthook.yml)

So in a Python project, pre-commit will surprise nobody. This repository has
no language, and lefthook is there already.

All three cannot be more than a help on your own computer. Whoever must be
sure lets the server check again.
