# "Which of these lines changes a price?"

You look after the small program that prints the tickets of a town's pool. Last
week the guard at the door told you: "The sign says that children pay less up to
15. Your program stops at 14." So you repaired that. While you were there, you
also changed the word `kid` to `child` everywhere, because the sign says child.
You put all of it in one commit, called it "Clean up", and asked Lena to read
it. Today she answers:

> I have looked at it twice, and I cannot say yes to it. Nearly every line is
> different. Which of them changes what somebody pays? If it is wrong, we find
> out on a hot Sunday with a queue at the door.

Your copy is in `work/16_readable_change`. Open a second terminal, go to that
folder and stay there for the whole unit. The program is written in Go, and you
only have to change words and numbers in it.

```
$ git show cleanup --stat --format=%s
Clean up

 README.md                     |  4 ++--
 docs/{kids.md => children.md} |  8 ++++----
 main.go                       | 10 +++++-----
 prices.txt                    |  6 +++---
 4 files changed, 14 insertions(+), 14 deletions(-)
```

`cleanup` is the branch with your commit. A branch is a name for a line of
commits, and `main` is the one that everybody uses. Look at your change the way
Lena did, with `git show cleanup`, and find the line that she means. Leave with
`q`.

(The pool and the people are invented.)

Also taught in: Golings `26_tooling/13_split_the_change` and
`26_tooling/14_keep_both_sides`, typescriptlings
`29_tooling/14_split_the_change` and `29_tooling/15_keep_both_sides`. There, the
two parts of the change are in different lines. Here one line belongs to both.
