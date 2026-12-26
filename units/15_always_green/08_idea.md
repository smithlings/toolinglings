# The idea

**A check that was never red has not told you anything yet. Make it red once,
on purpose, before you believe it.**

On a real project: open a pull request with a test that has to fail, look at
the red cross, and close it again. That takes five minutes. Do it after every
change to the workflow.

A smaller idea: **a word such as "lint" gets one meaning, in one place.**

**When it is not worth it:**

- You work alone, and the program is small. Then `npm test` before you share it
  is enough. An empty green server is worse than none, because one believes it.
- A check is allowed to fail for a while, for example with a version of Node
  that is not finished. That is what `continue-on-error` is for. Write next to
  it until when.

**What a green server does not say:** that the program is right. It says that
the checks that you have written did not find anything. On Friday there was a
test for 24:10. For the next mistake there is none yet.

## Your first thoughts

{{first 02_gate_green}}

## Your always green check

{{first 06_gate_believe}}
