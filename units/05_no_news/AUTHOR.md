# For authors. This gives the unit away

## What the learner asks next time

"Has it looked, and would I have heard?" About a backup, a smoke alarm, a form
that nobody has used for weeks, a quiet colleague.

## When the tool is not worth it

When somebody starts the check by hand and reads it, or when nobody would do
anything after the message. For three pages, reading them is a real answer.
Parts 5, 7 and 8 say so.

## What the check accepts and refuses

It runs `nightly.sh` on a good shop with 7 pages and 13 prices and on eleven
bad ones: three with a mistake, eight in which it cannot look or has nothing
to look at. Sound: one that stops at each step, in plain sh, and one that
counts and judges at the end, in bash. Wrong: `set -e`, `set -euo pipefail`
without a look at the codes of `grep`, and a changed folder name and nothing
else. `grep -rqs`, which is silent about a page that it cannot read, has a
test of its own, because root can read all.

A script that reads the output of `prices.sh` is fine. The check cannot see
the fifth way, that the script does not run. Part 8 is about it.

## What was tried, and what was not

Tried on Linux with dash, bash 5 and GNU grep. Not tried: macOS, Windows with
the `sh` of Git. We have not waited 60 days to see GitHub switch off a job.

## What is invented

The museum, Ilse, Marta and the scripts. The answers in part 7 were written by
an AI.

## Sources and when they were checked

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
