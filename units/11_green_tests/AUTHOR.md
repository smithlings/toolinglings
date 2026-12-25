# For authors. This gives the unit away

## What the learner asks next time

"What would have to go wrong for this to turn red?" It comes back with alerts,
with checklists that are ticked every week, and with reviews that always end
in "looks good".

## When the tool is not worth it

Part 8: a program that hardly asks its database, and a limit as a goal.

## What the check accepts and refuses

It runs the learner's program against the real table. Then it puts our own
`seats.ts` in place of theirs: right, right in another order, and broken in
five ways, and a broken `store.ts`. The learner's tests have to be green on the
first two and red on the others.

Sound: only the real table, the stand-in deleted; a strict stand-in for the
search and one test with the real table. Wrong: only the program repaired, a
test that calls everything, a swap outside `together`, no price of row A, only
a strict stand-in, a test that counts steps.

A test that uses a function of the learner's own in `seats.ts` fails with our
file. Part 5 says so.

## What was tried, and what was not

Tried on Linux with Node 26.15.1. The program, its tests and the coverage were
also tried with Node 24.21. Not tried: macOS, Windows, Testcontainers, a tool
for mutation testing. There is no track for Go or Python. No learner has gone
through it yet.

## What is invented

The theatre, Eva, Tom, the guests. The answer in part 7 was written by an AI.

## Sources and when they were checked

- `node --help` of version 26.15.1 for the coverage options, on 2026-12-25.
- [Testcontainers](https://testcontainers.com), opened on 2026-12-25.
