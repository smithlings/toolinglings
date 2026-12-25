# For authors. This gives the unit away

## What the learner asks next time

"What does this take for granted that is only true at my place?" And they try
nothing, something odd, the wrong place and a stop, before they hand it over.
About a table with formulas, a recipe for a deployment, a key under a stone.

## When the tool is not worth it

When a setting of the backup program does the same, when a thing runs once
under one's own eyes, or when what it removes can be made again. Parts 4, 7
and 8 say so.

## What the check accepts and refuses

It goes through four steps and stops at the first that does not hold, so that
somebody who is new to the shell has one thing to do at a time. It runs
`tidy.sh` in other folders, with a home and a current folder that have backups
of their own, and reads the names that `gone` has written down. Sound: the
names as arguments, an array in bash, and a script that reads line by line and
refuses to go on after a stop. Wrong: only `cd -- "$1"`, which takes `-` for
the folder before, `set -eu` and nothing else, quotes and nothing else, a note
that is written before the work, names out of `$(ls)`, and a code that is
thrown away.

For the stop, the check's own `gone` waits after the first file until the
check has ended `tidy.sh`. That does not depend on speed.

**Nothing is deleted.** Neither `gone` nor Yusuf's script has a command that
deletes, and `TestNothingIsDeleted` runs both in eight harmful ways, among
them `gone -rf /`, and compares all files of a test folder before and after.
The check does not start a script with `rm`, `mv`, `-delete`, `eval` and the
like in it, except in lines that begin with `#`. As a second net, programs
called `rm`, `mv` and so on stand first in PATH and do nothing. A stored wrong
answer tries each net. Neither is a cage: a learner who writes `: >file`, or
who hides the full path of a command on purpose, can still do harm, as
anywhere.

## What was tried, and what was not

Tried on Linux, `sh` being dash, and bash 5. Not tried: macOS and its older
bash, Windows with the `sh` of Git. A line break in a name is not in the
check, and part 7 says so.

## What is invented

Yusuf, Dana, Judith, Ben and their files. The answers were written by an AI.
The third story in part 8 is ours and told without names; there is no public
source for it.

## Sources and when they were checked

Read on 2026-12-25:

- [Steam for Linux, issue 3671](https://github.com/ValveSoftware/steam-for-linux/issues/3671),
  opened on 2015-01-14. The line and the comment are quoted by people in the
  discussion. How the variable was filled is what they say, not Valve.
- [GitLab on the outage of 31 January 2017](https://about.gitlab.com/blog/postmortem-of-database-outage-of-january-31/).
