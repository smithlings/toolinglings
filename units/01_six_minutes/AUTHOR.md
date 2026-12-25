# For authors. This gives the unit away

## What the learner asks next time

"Which question do I have, and does this tool answer it?" For something slow:
"is it busy, or does it wait?" About a report that comes late, a form in an
office, a queue in a shop.

## When the tool is not worth it

Nobody waits for the program, somebody can be asked, or the code is ours and a
time in the log is enough. Part 7 says so.

## What the check accepts and refuses

It runs `load a`, `b` and `c` again, with the server as it is and with one
that answers at once, and compares `found.txt` with that. For a busy program
it compares the time of computing, and for a waiting one the clock, so that
other programs on the machine do not change the result. Wrong: "all three
wait", and "a faster server helps whatever waits". A learner who guesses can
pass. The questions in part 5 are there for that.

The option `-fast` of `load` is only for the check, and no text names it.

## What was tried, and what was not

Tried on Linux, with bash and zsh. Not tried: macOS, Windows. PowerShell has
no `time` like that one. There, the learner can see in the task manager
whether a core is busy, but we have not tried whether three seconds are enough
for it. The numbers in part 6 are from one run of each.

## What is invented

Nora, Paul, the shop, the company and all their numbers. `load` is made for
this unit: the server is a part of the same program, on the same computer, and
the way to it is a pause of 20 ms. The texts were written by an AI.

## Sources and when they were checked

Read on 2026-12-25:

- t0st, [How I cut GTA Online loading times by
  70%](https://nee.lv/2021/02/28/How-I-cut-GTA-Online-loading-times-by-70/),
  2021-02-28, with the update of 2021-03-16. All numbers in part 7 are from
  there. We know the bug and its repair only from this report. "Seven
  years" is his number, too.
