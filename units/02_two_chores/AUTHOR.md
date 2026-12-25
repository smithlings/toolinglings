# For authors. This gives the unit away

## What the learner asks next time

"Can I write down all odd cases now, or does the list grow?" And: "can the
question be changed, so that nobody has to do this?" About a script for a few
photos, a table with formulas, a form.

## When the tool is not worth it

Here the tool is a package or a program of one's own. Things that are used
once, and a package that is in the project already. Part 9 says so. For Tomas
the answer is "no program".

## What the check accepts and refuses

There is no check, because nothing is built here. The next unit builds the
smaller of the two chores and has one. No test runs the commands of parts 4
and 5. We ran them by hand. dash prints the same numbers as bash. zsh prints
00000000 for 12a. The number 042 is left out here, because unit 03 lets the
learner find out what happens to it.

## What was tried, and what was not

The tables in parts 4 and 5 are from this machine, a Linux, with Node 26.15.1,
GNU date and Python 3.13.5, on 2026-12-25. The answers of `date -d` for "next
Friday" and "4 march" depend on the day. We did not try them on macOS, where
`date` is another program and has no such `-d`. We did not install dateutil;
what we say about it is from its manual. The date field was not tried in a
browser.

## What is invented

The choir, Livia, Emre, Tomas and what people typed. The answers in part 8
were written by an AI.

## Sources and when they were checked

Read on 2026-12-25:

- [Microsoft on 29 February 2012](https://azure.microsoft.com/en-us/blog/summary-of-windows-azure-service-disruption-on-feb-29th-2012/),
  for the story in part 9. The bug began at 16:00 on 28 February in Seattle
  time, was found at 18:38, and most parts could be used again at 5:23. The
  two answers for one year after 29 February 2028 are from our own runs.
- [dateutil, parser](https://dateutil.readthedocs.io/en/stable/parser.html),
  `dayfirst` and its default.
- [MDN on the date field](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/input/date):
  "the parsed value is always formatted yyyy-mm-dd".
