# For authors. This gives the unit away

## What the learner asks next time

"What does this need that is written down nowhere?" About a recipe, a way to
the office, a task that only one colleague can do.

## When the tool is not worth it

A script for one day, a library (partly), and pins that are tighter than the
need. Part 8 says so.

## What the check accepts and refuses

It clones what is committed and types the commands in the blocks of README.md:
today, with a registry that has newer versions, and with a Node that says it is
20.19.0. Lines with nvm, fnm, mise, volta, cd and git clone are left out. It
does not look at any file by itself.

Sound: `engines_and_lock`, and `own_check_and_example` with a preinstall script,
npm ci and an example file. Wrong: `exact_version` (the package of the package
moves), `lock_stays_at_home`, `settings_stay_at_home`, `only_a_file_for_nvm`.

A learner who really moves to plain-times 1.3.0 and changes the program passes
as long as the screen shows the same.

## What was tried, and what was not

- Node 24.21.0 and npm 11.19.0 on Linux. npm warns about engines, and stops with
  engine-strict.
- `npm install` in the shipped `ferry` writes a lockfile with 1.2.0, because
  that is what lies in node_modules.
- NOT tried: a real Node 20 or 22, macOS, Windows, Docker, uv. There is only a
  track for Node, because Go keeps the versions in go.mod by itself, and there
  was no pip on this machine.

## What is invented

The ferry, Sam, Kai, the packages plain-times and plain-pad, and the registry,
which speaks only as much as npm needs here. An AI wrote part 7.

## Sources and when they were checked

All read on 2026-12-25:

- https://docs.npmjs.com/cli/v11/configuring-npm/package-lock-json : intended to
  be committed, and the same tree for everybody.
- https://docs.npmjs.com/cli/v11/configuring-npm/package-json : engines is "advisory
  only" without engine-strict.
- https://docs.npmjs.com/cli/v11/commands/npm-ci
- https://github.com/nvm-sh/nvm : .nvmrc.
- MDN browser-compat-data: Object.groupBy since Node 21.0.0.
- https://github.com/nodejs/Release : Node 20 ended in April 2026, 22 goes on
  until April 2027.
