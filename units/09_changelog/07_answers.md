# Three answers, and one that looks right

An AI wrote these. Each of the first three passes the check.

**One line in cliff.toml.**

```
protect_breaking_commits = true
```

"Any breaking changes will be protected against being skipped", says the
manual. The smallest repair. The change of Karel now has a heading of its own,
but the heading is the type, `chore`, and tells Noor nothing.

**A group for what breaks, before all others.**

```
{ field = "breaking", pattern = "true", group = "You have to do something" },
```

It has to be the first line of `commit_parsers`, because the first one that
fits wins. Now Noor sees at a glance what she has to do, also for a `feat!`,
which stood under "New" before and looked harmless. Two lines more to
understand for whoever reads the file next.

**The check refuses it.** A `chore` is our own work, so it cannot break
anything for the shops. If it does, it is a `feat!` or a `fix!`. Then the
types are right, and `cliff.toml` stays as it is. But it has to look at the
last paragraph as well as at the `!`, and a hook can be skipped with
`git commit --no-verify`. Then nobody tells Noor.

**And one that looks right:**

```
{ breaking = true, group = "You have to do something" },
```

git-cliff 2.14.2 has no such setting. It says nothing about it, and nothing
changes. If you had stopped after writing it, all would look repaired. So the
check tries the notes and does not read the settings, and you should make one
breaking commit of your own and look.

## What we would take

The second, for the reader's sake. Somebody who says "the first, because we
break something once in two years" is right too.
