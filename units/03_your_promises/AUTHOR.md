# For authors. This gives the unit away

## What the learner asks next time

"What does it do when somebody gives it something odd, and how do they see
that?" About a table with formulas, a form, a script for one's own use that
somebody else gets.

## When the tool is not worth it

A program that is used once and whose output is read line by line, or one that
is still a game. Part 7 says so.

## What the check accepts and refuses

It reads the four promises, refuses those that contradict the letter of the
bank (`keep` and `cut`), and then runs the learner's program. "Skip" or
"refuse" for an empty line and "printed" or "not printed" are both sound, and
the check asks for what was promised. Stored as sound: awk that reads all
first, Go, plain shell. Wrong: `printf '%08d'`, a function of the language
that turns text into a number and takes `+5`, `cut`, a message without a code,
and "not printed" in a program that prints as it reads.

The program has to be one file `pad.*` in sh, bash, Python, Node or Go,
without packages. The check does not look at line ends from Windows, and not
at digits of other scripts. Part 6 names both.

## What was tried, and what was not

Tried on Linux: the stored answers, and one in Python and one in Node by hand.
In zsh, the line of part 2 prints 42 and not 34, so it is in a file that `sh`
runs. Not tried: macOS, Windows. There, `sh` has to be on the PATH for
`pad.sh`.

## What is invented

The choir, its people, the letter of the bank, Aylin. We do not know of a bank
that wants this very format. The answers in part 6 were written by an AI.

## Sources and when they were checked

No page is quoted. The outputs in part 2 are run by the tests, and the two
odd cases of part 6 were tried on 2026-12-25 with Python 3.13.5 and dash.
