# The idea

**A search can only be as good as the question that you ask at each step. Try
the question first where you know the answer: once where it is yes, once where
it is no, and once where nothing can be said.**

Git needs about five looks for 29 commits and ten for a thousand. Most of the
work is the script.

**When it is not worth it:**

- The message or a search tells you. Always try that first.
- You see at once what is wrong, and why it is like that.
- You cannot say for sure whether a commit is good. If something fails only
  sometimes, one look is not enough, and one wrong answer sends the search to
  the wrong half.
- It never worked. Then there is no good commit to begin with.
- The cause is outside the history: another version of a tool, another server,
  other data. Then the old commit fails today as well. You see that when you
  try your script on the good one.

**What it does not tell you:** whether that change was a mistake. It is only the
first one after which your script said something else.

It also works for other questions: since when does the page load slowly, since
when is the program so big, which change repaired this?

**In your own project** you need no new file, only a script such as this one.
Put your own commands in place of the big words, and do not commit it:

```
rm -rf OUTPUT
BUILD || exit 125
TEST
```

Try it on a commit that is good, on one that is bad, and on one that does not
build. `git bisect reset` ends the search and brings you back to your branch.

**What helps the next search:** every commit builds, and does one thing. Yusuf's
three commits without a file cost you more than the search did.

## Your plan at the beginning

{{first 02_gate_plan}}

## What you found

{{first 05_gate_found}}
