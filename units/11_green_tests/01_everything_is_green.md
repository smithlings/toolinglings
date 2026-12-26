# Everything is green

It is a quarter past seven in a small theatre. Eva works at the box office,
and there is a queue. A guest in seat A1 has a bad knee and would like to sit
where Ben sits, in A2. Ben does not mind. Eva types it in:

```
$ node desk.ts swap A1 A2
UNIQUE constraint failed: seats.seat
```

She writes the two names on a piece of paper. Then somebody wants one more
ticket for the first row. Eva can see that the last seat is empty:

```
$ node desk.ts free A
row A is full
```

The next morning, Tom looks at the program. He wrote it, and he was careful.
All tests are green. The build refuses everything with less than 90 percent
coverage, which means: of the lines of the program, so many have to run in the
tests. This program has 94 percent.

Your copy is in `work/11_green_tests`. It is TypeScript, and Node runs it and
brings the database. Nothing has to be installed besides Node. Run the tests
yourself, with `npm test`.

Also taught in: Golings 26_tooling/02_untested_branch, typescriptlings
24_architecture/15_choose_booking_tests, typescriptlings
29_tooling/06_untested_branch. There a line has no test, or you choose where
to test. Here nearly every line runs, and the tests still miss the mistakes.
