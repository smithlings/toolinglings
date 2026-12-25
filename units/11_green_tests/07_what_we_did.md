# What we did

An AI wrote this answer, and it is not the only one.

`swap` now takes both guests off their seats and then puts them back, inside
`together`, so that nobody is left standing if something fails. The search
goes up to the last seat, with `<=`.

There are three tests. One swaps two guests in a real table in memory. One
fills a row seat by seat and asks for the next free one. One asks for three
prices. The file `everything.test.ts` is gone. The coverage was 94.8 percent
before and is 95.5 now. The number hardly shows the difference.

For the prices and the search, a stand-in would do as well. For the swap it
does not, because the rule that was broken is a rule of the table.

## Four answers that look right

- **Repair the program and leave the tests.** Eva is happy today. The next
  person who tidies up `swap` breaks it again, with green tests.
- **More lines that run.** One more test calls everything with the real table
  and looks at nothing. It does notice when the table refuses. It does not
  notice A8.
- **A stricter stand-in and nothing else.** It refuses a seat that is taken.
  That is a good stand-in. But a mistake in `store.ts` itself, where the real
  commands to the database stand, is still out of its sight.
- **A test that counts the steps:** first remove, then remove, then put. It
  turns red when somebody writes the same thing in another order. Tests of
  this kind are repaired so often that nobody reads them any more.

Your first look:

{{first 02_gate_how_can_that_be}}

The limit:

{{first 06_gate_the_limit}}
