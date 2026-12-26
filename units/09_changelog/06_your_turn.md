# Your turn

Say the team stays with way C, because the notes are otherwise fine. Change
`work/09_changelog` so that nobody can break something for the shops in
silence. You may change `cliff.toml`, `scripts/check-message`, or both. This
has to hold afterwards:

- A breaking change is either in the notes or refused when somebody commits
  it. That goes for every type, and for both ways to mark it: the `!`, and a
  last paragraph with `BREAKING CHANGE: `.
- There is still a way to commit a breaking change. `feat!: ` works today and
  has to go on working.
- New things and repairs are in the notes, as they are now.
- Routine work stays out of the notes: `chore: Update the font library` or
  `ci: Keep the logs for a month`. The shops asked for that last year. It is
  still accepted as a commit.
- A message without a type is still refused.

The settings of git-cliff are described in
[its manual](https://git-cliff.org/docs/configuration/git). Try your change
with commits of your own. To take the newest one back:

```
git reset --hard HEAD~1
```

This also throws away changes to files that are not in a commit yet. So commit
your change to `cliff.toml` first, or copy it.

Then let the check look at it, in the terminal in the folder of the course:

```
go run ./cmd/toolinglings check 09_changelog
```

It makes commits in a copy of your repository and reads the notes that come
out. It does not read your settings.
