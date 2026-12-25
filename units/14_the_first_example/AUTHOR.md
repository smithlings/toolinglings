# For authors. This gives the unit away

## What the learner asks next time

"Who runs this line?" It comes back with the commands in a README, with the
steps for a new colleague, and with a plan for the day when the server burns.

## When the tool is not worth it

Part 8: code that only the team calls.

## What the check accepts and refuses

It makes the page and looks whether the old call is gone and an example is
there: with `go doc -ex`, with TypeDoc's JSON, with the text of the Python
function. Then it changes one line in the learner's function, twice, and wants
the command to stop: the answer is a week later, the arguments are swapped. It
also writes wrong days into the learner's files, one at a time. If the page
then shows such a day, the command has to stop.

Sound, Go: an example function; one with two answers. TypeScript: a file that
TypeDoc includes; a script that reads the examples out of the comments.
Python: `-m doctest`; a script that ends with the number of failures. Wrong:
an example without Output, only the comment corrected, no example, TypeDoc
alone, a file that only prints, `testmod()` with its result thrown away, a
file that only starts, and in each language a sound test next to a comment
with a wrong day.

The check needs the two lines of the function as they were. Part 5 says so.

## What was tried, and what was not

Tried on Linux: Go 1.27.5, Node 26.15.1 with TypeDoc 0.28.20 and TypeScript
6.0.3, Python 3.13.5, pdoc 16.0.0 for one page. npm refused TypeDoc 0.28.20
together with TypeScript 7.1.2. Part 9 was run in empty projects on 2026-12-25,
each example once right, once false and once missing. Not tried: macOS, Windows,
`go doc -http`, pkg.go.dev, Sphinx, other versions of Node and Python. No
learner has gone through it yet.

## What is invented

The town, Noor, the library, the days for the bins. The answer in part 7 was
written by an AI.

## Sources and when they were checked

All opened on 2026-12-25:

- [Testable Examples in Go](https://go.dev/blog/examples)
- [doctest](https://docs.python.org/3/library/doctest.html)
- [TypeDoc, include](https://typedoc.org/documents/Tags.__include_.html)
- `go help doc` of Go 1.27.5 for -ex and -http.
- [TypeDoc](https://typedoc.org/), how to install it, and `npm audit` for
  TypeDoc 0.28.20: two moderate warnings, both from `minimatch`.
- TypeDoc's peerDependencies in the npm registry: TypeScript 5.0 to 6.0.
