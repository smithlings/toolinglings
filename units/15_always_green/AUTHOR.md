# For authors. This gives the unit away

## What the learner asks next time

"When was this last red?" About a smoke alarm, a form that everybody signs, a
backup that reports success every night.

## When the tool is not worth it

Alone with a small program, the README is enough. actionlint is shown first and
finds nothing, on purpose: the tool is good, and the question is another one.

## What the check accepts and refuses

It reads the workflow with a small YAML reader of its own (`check/yaml.go`)
and runs the `run` steps with the shells that GitHub names in its docs. It
does so for a good change, a failing test, a lint finding in src, and a
package.json that does not fit the lockfile. Then it gives the script `lint`
another meaning and looks whether hook, README and server notice.

`${{ }}` in a run line, containers, other shells and most conditions are not
understood. The check then says that it cannot go on and that this is not the
learner's fault. A matrix is taken as one run, with the Node that is there.

Sound: `plain`, `keeps_the_report` with two jobs, pipefail and a hook that also
tests, `defaults_and_matrix`, and `red_at_the_end`, where a last step looks at
the outcome of the test. Wrong: `skipped_job`, `may_fail`, `still_a_pipe`,
`still_npm_install`, `only_main`, and `three_times_lint` (everywhere the same
command, but three definitions).

## What was tried, and what was not

- actionlint 1.7.12 finds nothing in the shipped file, and nothing in the wrong
  answers `still_a_pipe` and `still_npm_install`.
- zizmor 1.33.1 on a file with the same mistakes: only questions of safety, such
  as actions that are not pinned to a hash. It is not in the unit.
- Node 24.21.0, npm 11.19.0, Linux.
- The two workflows of part 9: a test runs their steps on a small project, good
  and with a failing test, and actionlint reads them.
- NOT tried: a run on GitHub, macOS, Windows, Node 22.

## What is invented

The town, Priya, the board, plain-lint. Its two archives were made with
`npm pack`. An AI wrote the answers in part 7.

## Sources and when they were checked

All read on 2026-12-25:

- https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  for continue-on-error, the shells and the filters.
- https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows
  for pull_request.
- https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches
  for checks that are required.
- GitHub Docs, "Control jobs with conditions", for the job that is skipped. The
  link is in part 7.
- https://docs.npmjs.com/cli/v11/commands/npm-ci and npm-install: ci stops, and
  install lets package.json win and updates the lockfile.
- https://git-scm.com/docs/git-commit for --no-verify.
- Versions of the actions: the newest releases on GitHub, checkout v7.0.1,
  setup-node v7.2.0, upload-artifact v7.0.2.
