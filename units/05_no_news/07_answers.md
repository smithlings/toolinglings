# Two answers, and two that look right

An AI wrote these.

**Stop at each step.** The search, with all three codes of `grep`:

```
grep -r 'test@shop\.example' site
case $? in
0) stop "the test address is in a page" ;;
1) ;;
*) stop "could not search the pages" ;;
esac
```

`stop` is a small function that prints its text and ends with 1. The prices
come without a chain: first into the file, and if that went wrong, show the
file and stop.

**Count first, judge at the end.** It goes through all pages and counts them,
and counts those with the address, too. In the last line stands the judgement:
more than 0 pages, more than 0 prices, none with the address. It needs bash
for `set -o pipefail`, with which a chain fails when one part of it fails.

This one was silent itself at first. It counted the prices with `grep -c`, and
for an empty file that prints 0 and ends with 1. With `set -e` the script
stopped there, without a word. The check of this unit found it, we had not
seen it.

The sentence of a good night is now "all good, 3 pages, 4 prices, 0 wrong". If
it says "1 page" one day, somebody can wonder.

**What looks right:**

- `set -e` at the top, "stop at the first error". It does not see the chain
  with `tee`, and it does not look at what stands behind an `if`.
- `set -euo pipefail` and no `/dev/null`. The prices are right now. But if the
  folder gets a new name again, `grep` complains, `if` takes the 2 for "not
  there", and the last line says "all good".

**And no tool?** With three pages, Ilse can read them herself after each
change. For her it may be the better way. A check is worth it when there are
many pages, many hands, or changes that nobody looks at.
