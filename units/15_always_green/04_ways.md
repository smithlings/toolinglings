# Who has the last word?

A check can run in several places. None of them replaces the others:

| Where | Good at | Fails when |
| --- | --- | --- |
| README: a person types it | no setup, every computer | one forgets it |
| Hook: Git starts it | tells you in seconds | `git commit --no-verify` |
| Server: nobody has to think | the same for all | it was told to look away |

Only the server sees every change, on a computer where nobody has repaired
something by hand. So it has the last word. The other two save you the wait.

If you have no server at all, a line in the README can be enough for a project
of one person.

**One definition of each task.** In a project with npm, the usual place is
`scripts` in `package.json`. There stands what `lint` and `test` mean, and all
others only say `npm run lint` and `npm test`. In a Go project the commands
themselves are the definition, `go vet ./...` and `go test ./...`. If you have
several languages in one folder, a small file with tasks can hold them, for
`make`, `just` or Task. That is one more tool for everybody, so do not begin
with it.
