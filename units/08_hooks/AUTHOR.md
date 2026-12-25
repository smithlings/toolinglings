# For authors. This gives the unit away

## What the learner asks next time

"Does this check look at what will really be used?" and "who skips it, and
why?" About a proof that is read before the last change, a fire drill that
everybody knows about, a form.

## When the tool is not worth it

Working alone with an editor that tidies, a check that is slow by nature, or a
mistake that can be made impossible elsewhere. Part 8 says that the screens
should sort by time, which would need no hook at all.

## What the check accepts and refuses

It commits in copies of the repository and looks at the commits, never at the
settings. Repairing and refusing are both fine. Sound: only look, repair with
`stage_fixed`, a script of one's own in `core.hooksPath` that reads the staged
version. Wrong: repair without staging (that is how it is shipped), staging
the whole folder, looking at all files, a script that reads the disk and
splits names, leaving the drawing in the commit, a good script beside the old
`lefthook.yml`.

`scripts/draw` is replaced by one that leaves a mark, so nothing depends on
time. If lefthook has settings, `lefthook install` runs first.

## What was tried, and what was not

Tried on Linux with lefthook 2.3.3 and git 2.47.3: all answers, the texts, the
hook by hand. pre-commit 4.7.0 was tried on 2026-12-24 with the same cases: it
refuses and leaves the repair on the disk. A learner can use it here only if
it is installed for `core.hooksPath` or in `.git/hooks`; the check was not
tried with it. lint-staged was not tried. The last part was tried with Biome
2.6.12 after the last part of unit 07, in one repository, and `npm ci` in a
clone, with `--omit=dev`, without `.git` and with `core.hooksPath` set. Not
tried: macOS, Windows, Docker.

## What is invented

The boats, the people, the scripts. The answers in part 7 were written by an
AI.

## Sources and when they were checked

All read on 2026-12-25.

- [githooks](https://git-scm.com/docs/githooks): `--no-verify`,
  `core.hooksPath`.
- [lefthook, stage_fixed](https://github.com/evilmartians/lefthook/blob/master/docs/configuration/stage_fixed.md)
- [pre-commit](https://pre-commit.com) and
  [lint-staged](https://github.com/lint-staged/lint-staged): both put aside
  what is not staged.
- The settings of CPython, Django, Vite, Vue, n8n and Discourse, linked in
  part 5.
- [lefthook, glob](https://lefthook.dev/configuration/glob/) and the pages on
  installing, `install`, `uninstall` and `validate`, for the last part.
