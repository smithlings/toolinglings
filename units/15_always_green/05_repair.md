# Your turn: a server that one can believe

Change `check.yml`, `hooks/pre-commit`, `README.md` and, if you like,
`package.json`. When you are done, all of this is true:

1. The server looks at each pull request to `main`. (A pull request is the
   question "may this go into main?". Afterwards is too late.)
2. It is red when a test fails.
3. It is red when lint finds something in `src`.
4. It is red when `package.json` asks for something else than
   `package-lock.json` has written down.
5. It is green when all is well.
6. The README, the hook and the server all call the lint of `package.json`. Its
   name is `lint`. What it looks at is your decision.

Some facts that you may need:

- `npm install` and `npm ci` both install. They differ in what they do when the
  two files of demand 4 do not agree. `npm help ci` tells you.
- `A | B` hands the output of A to B. The exit code is the one of B, and `tee`
  is always content.
- GitHub runs each step with `bash -e`, which stops at the first command that
  fails. If you write `shell: bash` in a step, it uses `bash -eo pipefail`, and
  then a pipe fails when any part of it fails.
- A step with `if: success() || failure()` also runs after a step that failed.
- Somebody wanted a report also when a test fails. That is a fair wish, and you
  can keep it.
- In `README.md`, the check types only what stands in a block with three
  backticks.

You may repair the board, too (hours should begin again after 23). The check
does not ask for it. It brings its own programs, good and bad ones.

```
go run ./cmd/toolinglings check 15
```

It does on your computer what the server would do: it takes the `run` lines of
your workflow and runs them, in a fresh folder, for five different changes. It
knows the common parts of such a file, and says so when it meets something
else. **It is not GitHub.** The first real pull request is still a test.

After the questions on the next page come our answers.
