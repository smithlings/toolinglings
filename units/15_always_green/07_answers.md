# Five reasons for green

An AI wrote this part. Compare the reasons with what you found.

1. `continue-on-error: true` says that the step may fail. Somebody wrote it for
   the report, and the comment even says so.
2. `| tee report.txt` hides the failure a second time. If you only took out
   the first one, the server stayed green. You notice the second one only when
   you try it.
3. `|| true` after lint: "if it fails, do something that never fails".
4. `npm install` makes the lockfile fit, on the server's own copy. Everybody
   else gets something different, and nobody is told.
5. The workflow ran only after a change was in `main`.

None of it is a typing mistake, so actionlint had nothing to say.

A sixth reason is not in this file, and it is common: a job with an `if` that
is not true. GitHub skips the job, and it counts as a success, also where a
check has to pass before a change goes in.
[GitHub](https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/control-jobs-with-conditions)

One way to write the steps:

```yaml
on:
  push:
    branches: [main]
  pull_request:

# and in the job, after checkout and setup-node
      - run: npm ci
      - run: npm run lint
      - name: Test
        shell: bash
        run: npm test | tee report.txt
      - name: Keep the report
        if: success() || failure()
        uses: actions/upload-artifact@v7
        with:
          name: report
          path: report.txt
```

Without the report, `npm ci`, `npm run lint` and `npm test` are enough. Ask
who reads it before you keep it.

**What is still missing.** A red server stops nobody by itself. On GitHub, a
rule for the branch `main` can say that a check has to pass before a change goes
in. That is a setting on the website, and no file here can show it to you.

**What does lint look at?** With `src test` in `package.json`, you had to
repair one line in the test. With `src` alone, nothing. Both are fine, but
decide it once.
