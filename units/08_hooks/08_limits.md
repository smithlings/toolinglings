# What it does not catch, and when to do without

**What a hook does not catch**

- `git commit --no-verify`, and a clone in which nobody has installed the
  hooks. Try it in your repository: neither leaves a trace.
- A change that somebody makes on the website of the host. No hook of yours
  runs there.
- Mila's 09:15 when the boat really goes at 09:45. That line is tidy, but
  wrong.

So a hook saves time, but it proves nothing. If untidy times must never reach
the screens, the same `scripts/tidy --check` has to run on the server, or in
the program that fills the screens. That last one would be the best place: a
screen that sorts by time and not by text needs no hook.

**When it is not worth it**

- You work alone, and your editor tidies when you save.
- The check takes longer than a few seconds, and nobody can make it quicker.
  Leave it to the server.
- The mistake can be made impossible elsewhere, as with the screens.
