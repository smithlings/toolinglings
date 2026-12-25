# The idea

**A change is a letter to somebody who has to say yes to it. One question in
each letter.**

"Is it still the same?" and "is this right?" are two questions. If a commit
asks both, the reader answers neither of them. When you bring two changes
together, it is the other way round: each one is right by itself, and
somebody has to ask whether both are still true.

**When it is not worth it:**

- Nobody has to say yes, and nobody will look for the reason later.
- The two parts make no sense alone. A new price and the test for it belong in
  one commit.
- You notice at the end of a long day that seven things are mixed. Take out
  the one that somebody has to think about, and say in the message what the
  rest is.
- The others already have your commit. Then do not take it apart any more, and
  explain it.

**What it does not do:** a small commit can still be wrong. Lena still has to
ask who said 15.

A rename that touches many files is best brought in quickly, on a day when
nobody has a long branch open. Tell the others before you do it, as you could
have told Omar.

## Your first thoughts

{{first 02_gate_reader}}

## What you have seen

{{first 06_gate_both}}
