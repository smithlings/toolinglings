# Credits

Where the facts come from. The date is the day on which we last read the page.
Short quotations are marked as such, and nothing else was copied.

The tools themselves are not part of this course. `setup` fetches them from
their projects:

- [actionlint](https://github.com/rhysd/actionlint)
- [Betterleaks](https://github.com/betterleaks/betterleaks)
- [Biome](https://biomejs.dev)
- [git-cliff](https://git-cliff.org)
- [gitleaks](https://github.com/gitleaks/gitleaks)
- [golangci-lint](https://golangci-lint.run)
- [lefthook](https://lefthook.dev)
- [oasdiff](https://github.com/oasdiff/oasdiff)
- [TypeDoc](https://typedoc.org)

## units/01_six_minutes

Read on 2026-12-25:

- t0st, [How I cut GTA Online loading times by
  70%](https://nee.lv/2021/02/28/How-I-cut-GTA-Online-loading-times-by-70/),
  2021-02-28, with the update of 2021-03-16. All numbers in part 7 are from
  there. We know the bug and its repair only from this report. "Seven
  years" is his number, too.

## units/02_two_chores

Read on 2026-12-25:

- [Microsoft on 29 February 2012](https://azure.microsoft.com/en-us/blog/summary-of-windows-azure-service-disruption-on-feb-29th-2012/),
  for the story in part 9. The bug began at 16:00 on 28 February in Seattle
  time, was found at 18:38, and most parts could be used again at 5:23. The
  two answers for one year after 29 February 2028 are from our own runs.
- [dateutil, parser](https://dateutil.readthedocs.io/en/stable/parser.html),
  `dayfirst` and its default.
- [MDN on the date field](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/input/date):
  "the parsed value is always formatted yyyy-mm-dd".

## units/03_your_promises

No page is quoted. The outputs in part 2 are run by the tests, and the two
odd cases of part 6 were tried on 2026-12-25 with Python 3.13.5 and dash.

## units/04_hand_it_over

Read on 2026-12-25:

- [Steam for Linux, issue 3671](https://github.com/ValveSoftware/steam-for-linux/issues/3671),
  opened on 2015-01-14. The line and the comment are quoted by people in the
  discussion. How the variable was filled is what they say, not Valve.
- [GitLab on the outage of 31 January 2017](https://about.gitlab.com/blog/postmortem-of-database-outage-of-january-31/).

## units/05_no_news

Read on 2026-12-25:

- [GitLab on the outage of 31 January 2017](https://about.gitlab.com/blog/postmortem-of-database-outage-of-january-31/):
  the version of `pg_dump`, the refused mails (DMARC), "there was no
  ownership".
- [GitHub, events that trigger workflows](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#schedule):
  "automatically disabled when no repository activity has occurred in 60
  days".
- [POSIX, grep](https://pubs.opengroup.org/onlinepubs/9799919799/utilities/grep.html),
  the exit status, and
  [the shell](https://pubs.opengroup.org/onlinepubs/9799919799/utilities/V3_chap02.html),
  the exit status of a pipeline.

## units/06_works_here

All read on 2026-12-25:

- <https://docs.npmjs.com/cli/v11/configuring-npm/package-lock-json> : intended to
  be committed, and the same tree for everybody.
- <https://docs.npmjs.com/cli/v11/configuring-npm/package-json> : engines is "advisory
  only" without engine-strict.
- <https://docs.npmjs.com/cli/v11/commands/npm-ci>
- <https://github.com/nvm-sh/nvm> : .nvmrc.
- MDN browser-compat-data: Object.groupBy since Node 21.0.0.
- <https://github.com/nodejs/Release> : Node 20 ended in April 2026, 22 goes on
  until April 2027.

## units/07_format_and_lint

Opened on 2026-12-25:

- `biome explain noFloatingPromises`, version 2.6.12: group nursery, default
  severity info, not in the recommended rules.
- The list of linters of golangci-lint and the list of rules of Biome, linked
  in part 5.
- [no-floating-promises](https://typescript-eslint.io/rules/no-floating-promises/)
  of typescript-eslint: read, not tried.
- [Biome, getting started](https://biomejs.dev/guides/getting-started/) and
  [golangci-lint, local installation](https://golangci-lint.run/docs/welcome/install/local/),
  for part 9.
- Checksums: golangci-lint-2.16.0-checksums.txt of the release; Biome through
  the lockfile in npm/.

That Rust and Prettier have the commands in the table is general knowledge and
was not tried.

## units/08_hooks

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

## units/09_changelog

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

## units/10_leaked_key

All read on 2026-12-25.

- [GitHub, removing sensitive data from a repository](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/removing-sensitive-data-from-a-repository),
  with the quotation in part 5.
- [GitHub, push protection](https://docs.github.com/en/code-security/concepts/secret-security/push-protection)
- [gitleaks](https://github.com/gitleaks/gitleaks), its page: the settings, the
  fingerprints, and the note that it is feature complete. The number of rules
  was counted in the default settings of 8.30.1: 222.
- [RFC 5737](https://www.rfc-editor.org/rfc/rfc5737), the address in the log.
- [Betterleaks](https://github.com/betterleaks/betterleaks), its page and its
  manual of the settings.
- gitleaks on installing and on pre-commit, and
  [actions/checkout](https://github.com/actions/checkout) for `fetch-depth`.

## units/11_green_tests

- `node --help` of version 26.15.1 for the coverage options, on 2026-12-25.
- [Testcontainers](https://testcontainers.com), opened on 2026-12-25.

## units/12_which_change

- <https://git-scm.com/docs/git-bisect> for the exit codes and `skip`. It advises
  to keep the script outside of the repository. Here it lies in the folder and
  is not committed, so a checkout leaves it alone. Read on 2026-12-25.

## units/13_openapi

- `oasdiff breaking --help` and `oasdiff diff --help`, version 1.46.0, on
  2026-12-25.
- [Installing oasdiff](https://github.com/oasdiff/oasdiff/blob/main/docs/INSTALL.md)
  and the README of [actions/checkout](https://github.com/actions/checkout), on
  2026-12-25, for part 9.
- The checksums: checksums.txt of release v1.46.0, on 2026-12-25. The files
  for macOS, Windows and Linux on amd64 were downloaded and compared.
- [FastAPI, first steps](https://fastapi.tiangolo.com/tutorial/first-steps/),
  on 2026-12-25: it generates an OpenAPI schema for the application.

## units/14_the_first_example

All opened on 2026-12-25:

- [Testable Examples in Go](https://go.dev/blog/examples)
- [doctest](https://docs.python.org/3/library/doctest.html)
- [TypeDoc, include](https://typedoc.org/documents/Tags.__include_.html)
- `go help doc` of Go 1.27.5 for -ex and -http.
- [TypeDoc](https://typedoc.org/), how to install it, and `npm audit` for
  TypeDoc 0.28.20: two moderate warnings, both from `minimatch`.
- TypeDoc's peerDependencies in the npm registry: TypeScript 5.0 to 6.0.

## units/15_always_green

All read on 2026-12-25:

- <https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax>
  for continue-on-error, the shells and the filters.
- <https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows>
  for pull_request.
- <https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches>
  for checks that are required.
- GitHub Docs, "Control jobs with conditions", for the job that is skipped. The
  link is in part 7.
- <https://docs.npmjs.com/cli/v11/commands/npm-ci> and npm-install: ci stops, and
  install lets package.json win and updates the lockfile.
- <https://git-scm.com/docs/git-commit> for --no-verify.
- Versions of the actions: the newest releases on GitHub, checkout v7.0.1,
  setup-node v7.2.0, upload-artifact v7.0.2.

## units/16_readable_change

- <https://git-scm.com/docs/git-merge> for the marks of a conflict, and
  https://git-scm.com/docs/git-diff for --word-diff. Read on 2026-12-25.

## units/17_one_afternoon

There are no facts from outside in this unit. On 2026-12-25 the parts were
compared with the units 10 and 15, to which part 6 refers.

## Format

- [rustlings](https://github.com/rust-lang/rustlings): the idea of small tasks
  with a runner, and the ending of the name.
