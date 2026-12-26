# The idea

**What is not written down is only true on your computer. Somebody who starts
from nothing finds it in an hour, and you do not find it in a year.**

So start from nothing yourself, now and then: a new clone in an empty folder,
and only what the README says. A server that checks each change does the same
thing every day.

**What a lockfile does not repair:**

- the version of Node, Go or Python itself,
- files that are not in Git, and settings of your shell,
- the system: Windows or Linux, the time zone, the language,
- a hole in the version that it holds. It holds that one, too, until somebody
  changes it. So a lockfile needs a day on which you update,
- a package that its author has taken away.

**When it is not worth it:**

- A script that runs once and that nobody will start again.
- If you write a library: others install it with their own versions. Your
  lockfile holds yours, and theirs can still be different. So also test with
  the newest ones.
- Do not pin what nobody needs. If each project wants exactly Node 24.21.0, Sam
  installs a new one for each of them. Say what it needs, and no more.

## What you saw first

{{first 02_gate_differences}}

## After Sam

{{first 06_gate_next}}
