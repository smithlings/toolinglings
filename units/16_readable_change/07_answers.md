# What Git cannot know

Git asked you about `main.go` and `prices.txt`, because both of you had changed
the same lines there. After that, the program could be built. And if you
stopped at that point, this is what it printed:

```
age      wednesday  other days
 0 - 15       free        free
16 - 99       5.50        5.50
```

Every child for free, all summer. The reason is in `days.go`. Omar made this
file, so nobody else had changed it, and Git took it without a word. In it he
asks for the prices `kid` and `kid_wednesday`, and after your change there is
no price with such a name.

**Git compares lines. That two changes fit together is something that only a
test or a person can see.** You can meet this without any question from Git at
all: one person gives a thing a new name, another one uses the old name in a
new place.

A good order is therefore: repair what Git asks about, search for the old name
(`git grep -i kid`), start the program, commit.

An AI wrote these answers to the last questions. Compare the reasons.

- **One line for two changes.** Repair first: write 15 into `prices.txt` and
  on the paper, commit. Then take everything else from `cleanup`. That is the
  shorter way here, because the second commit is "the rest".
- **Two commit messages.** "Children of 15 pay the price for children" and "Say
  child and not kid, no price changes". Lena knows from the second one how to
  read it: she starts the program before and after, and compares.
- **Another way to bring in Omar's change** is to put his commit on top of
  yours, with `git cherry-pick` or `git rebase`. The questions are the same,
  and `days.go` is just as quiet.
