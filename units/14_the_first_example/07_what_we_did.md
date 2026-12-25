# What we did

An AI wrote this answer, and it is not the only one.

- **Go:** the lines in the comment are gone. A function `ExampleNext` calls
  `pickup.Next("paper", "2027-06-07")`, prints the day, and ends with
  `// Output: 2027-06-10 <nil>`. The command is `go test ./...`, which was there
  anyway.
- **Python:** the call in the text has the right order now. The command is
  `python3 -m doctest pickup.py`.
- **TypeScript:** the example is a file, `pickup.example.ts`. It calls the
  function and compares the answer with `assert.equal`. The comment includes
  that file. The command makes the page and then runs the file.

## Answers that look right

- **Only correct the line.** Noor can work. In a year there is another Noor.
- **Go: an example without `// Output:`.** It stands on the page, and
  `go test` is green. Go compiles it and never runs it. It would notice a
  function that has a new name, but not a wrong day.
- **Python: `doctest.testmod()` in a line of its own.** It prints a long report
  about the failure and ends with 0. The build is green, with a page full of
  stars in its log.
- **TypeScript: TypeDoc with `--treatWarningsAsErrors`.** That is a good
  setting. It stops at a link that leads nowhere. It does not know whether an
  example is true.
- **A test of the function, next to a comment.** The test is green, also when
  the comment is wrong. That was the state on Noor's morning.
- **An example that runs and only prints.** Somebody would have to look.

Your first look:

{{first 02_gate_whose_morning}}

Which examples:

{{first 06_gate_which_examples}}
