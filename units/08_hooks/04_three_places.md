# Three places for one file

A file in Git is in three places: on the disk, in the list of what the next
commit will have, and in the last commit. The middle one is called staged, and
`git add` puts a file there as it is at that moment.

`scripts/tidy` works on the disk. The hook ran after `git add`, so it repaired
a version that nobody was going to commit. After the commit, `git diff` shows
the tidy lines as new work:

```
$ git diff --stat
 tours/North Pier.txt | 4 ++--
 1 file changed, 2 insertions(+), 2 deletions(-)
```

It also happens the other way round. You stage a tidy file and go on writing
in it. A hook that reads the disk now stops you, because of a line that is
not in the commit.

So the first question is **"does it look at what will be committed?"**

The second question: what is worth waiting for, and when? A commit is a small
step, made many times a day. A push is rarer, and the server is patient. The
one who skips a slow hook skips the good part of it, too.
`git commit --no-verify` is always there. Git's own manual
[says so](https://git-scm.com/docs/githooks).
