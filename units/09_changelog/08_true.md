# The true story, and the limits

**The true story.** Two courses beside this one, Golings and typescriptlings,
had this fault, with the same text in both `cliff.toml`. The check accepted
`chore!:`, and `cliff.toml` skipped every `chore`. No harm was done, because
there was no such commit yet. It came out on 24 December 2026, when we tried
one commit of each kind to prepare this unit. Both have the first repair now.

We had expected another fault: that a type which `cliff.toml` does not name at
all, such as `perf`, vanishes. We tried that too, and git-cliff 2.14.2 lists
it under its own name. It vanishes only with `filter_commits = true`, and then
git-cliff warns that something was skipped, but not what.

**What this does not catch**

- A breaking change that its author did not notice, or did not mark. No tool
  here reads the code.
- A pull request that is merged as one commit. Its title may become the
  message, and your hook has never seen it. Then the check has to run on the
  server too.
- Notes that are complete, and that nobody understands. "Read labels.toml
  instead of labels.ini" does not tell Noor what to do on Saturday.

**When it is not worth it**

- You are the only reader of the notes, or there are no readers.
- Releases are rare, and one person knows everything in them. Write the notes
  by hand, for people.
- Your team does not want types in its messages. A convention that half of the
  team follows gives notes with half of the changes, and they look complete.
