# Make it

What has to be true at the end:

1. Two guests can change places in the real table, and neither is lost. If
   something fails in the middle, both keep the seats that they had.
2. The search offers A8 when A1 to A7 are taken, and says that a full row is
   full.
3. Your tests turn red when somebody breaks one of these again: the swap, the
   last seat, the price in row A or B, or the removing of a guest in
   `store.ts`.
4. Your tests stay green when somebody writes `swap` in another way that is
   right too. Ask only what comes out. The steps may differ.
5. `store.ts` stays as it is, and so do the names of the three functions in
   `seats.ts`.

You decide which test uses the stand-in and which the real table. You may
change the stand-in, delete it, and delete any test. How high the coverage is
in the end does not matter to the check.

The check puts a program of ours in place of your `seats.ts`, right at first
and then broken in one place after the other, and runs your tests on each. It
has only the three functions. So a helper that your tests need belongs into
the tests.

```
go run ./cmd/toolinglings check 11_green_tests
```
