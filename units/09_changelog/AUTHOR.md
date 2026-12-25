# For authors. This gives the unit away

## What the learner asks next time

"These two read the same thing. Has anybody sent one example of each kind
through both?" About a form and the program behind it, a price list and a
till, two calendars.

## When the tool is not worth it

Few releases, one person who knows them all, no readers, or a team that does
not want types in its messages. Part 8 says so, and way A is a real answer.

## What the check accepts and refuses

It commits two good messages, two routine ones and six breaking ones in a copy
and reads the notes. Sound: `protect_breaking_commits`, a group for breaking
changes first, a message check that refuses them as our own work. Wrong: the
key `breaking = true`, which git-cliff ignores in silence; a message check
that only knows the `!`; listing everything, which the shops did not want.

It calls `scripts/check-message FILE` and `cliff.toml`, so these two names have
to stay. A learner who moves to another tool cannot use the check.

## What was tried, and what was not

Tried on Linux with git-cliff 2.14.2 and git 2.47.3: all answers, the hook,
setup, --remove. Not tried: macOS, Windows, arm64, Docker, a merge on GitHub.

## What is invented

The shops, the people, `labelpress` and its history. The answers in part 7
were written by an AI. The story in part 8 is true; the repairs are in
`cliff.toml` of both courses.

## Sources and when they were checked

All read on 2026-12-25.

- [Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/),
  the numbered rules.
- [git-cliff, the git section](https://git-cliff.org/docs/configuration/git),
  read as its source in the project's repository. The quotation is from there.
- The first pages of [towncrier](https://github.com/twisted/towncrier),
  [Changesets](https://github.com/changesets/changesets) and
  [release-please](https://github.com/googleapis/release-please), and
  [GitHub on release notes](https://docs.github.com/en/repositories/releasing-projects-on-github/automatically-generated-release-notes).
- git-cliff's pages on installing with npm and Python, and
  [actions/checkout](https://github.com/actions/checkout) for `fetch-depth`.
