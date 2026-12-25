# For authors. This gives the unit away

## What the learner asks next time

"Who has a copy of the old promise?" It comes back with names of columns in an
export, with the options of a command, and with the format of a file that
another team reads.

## When the tool is not worth it

One team, one delivery: part 8. The unit names "no tool" first in part 3.

## What the check accepts and refuses

It never reads how the learner did it. It changes our own `types.go`, writes
the file again where both sides follow, and runs the two commands. Then it
asks the learner's server for a loan.

Sound: the old name again, with `diff` and `oasdiff breaking --fail-on ERR`;
both names at once, with `oasdiff diff --fail-on-diff` for the drift and
`--fail-on WARN`; a Go test for the drift. Wrong: the build writes the file,
`oasdiff breaking` for the drift, oasdiff without
`--fail-on`, the file compared with itself, `cmp`, the file follows the
server, a new `released.json`.

If a learner changes how `describe` works, the check does not see it: it uses
our `main.go` and `describe.go` for its own cases.

## What was tried, and what was not

Tried on Linux with oasdiff 1.46.0 and Go 1.27.5: 15 changes to a file, among
them the five of part 3. Without `--fail-on` it ended with 0 for all 15. Taking
out the answer 409 was not reported with ERR or WARN.

Part 9: both ways to install, the file as printed and the tags were tried in an
empty repository on Linux on 2026-12-25. A field that is not in `required` and
gets a new name is only information, so ERR and WARN say nothing. A missing tag
ended with 102. `fetch-depth` is from the README of actions/checkout, not tried.

Not tried: macOS, Windows, any other tool for the same job. No learner has gone
through it yet. That an app ignores a field it does not know is true for the
usual ways of reading JSON, and an app can be written so that it is false.

## What is invented

The library, Sanne, Karim, the 200 phones, the server and its fixed Monday.
The answer in part 7 was written by an AI.

## Sources and when they were checked

- `oasdiff breaking --help` and `oasdiff diff --help`, version 1.46.0, on
  2026-12-25.
- [Installing oasdiff](https://github.com/oasdiff/oasdiff/blob/main/docs/INSTALL.md)
  and the README of [actions/checkout](https://github.com/actions/checkout), on
  2026-12-25, for part 9.
- The checksums: checksums.txt of release v1.46.0, on 2026-12-25. The files
  for macOS, Windows and Linux on amd64 were downloaded and compared.
- [FastAPI, first steps](https://fastapi.tiangolo.com/tutorial/first-steps/),
  on 2026-12-25: it generates an OpenAPI schema for the application.
