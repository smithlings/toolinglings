# Your turn: two changes, two commits

Make a branch `split` that begins at `main`. It says the same as `cleanup`, in
at least two commits:

- At the end, all files are the same as in `cleanup`.
- One commit changes what somebody pays, and gives nothing a new name.
- All others change no price at all. So the program works after each of them.

Which one comes first is up to you. The program can print all prices, and that
helps you to see whether something has changed:

```
$ go run . table
age      wednesday  other days
 0 -  3       free        free
 4 - 14       3.00        3.00
15 - 99       5.50        5.50
```

Useful commands:

```
git switch --create split main      a new branch that begins at main
git checkout cleanup -- FILE        take a file as it is in cleanup
git mv OLD NEW                      give a file a new name
git diff --cached                   what the next commit will hold
git add --all                       put everything in the next commit
git commit -m "What it does"
git diff cleanup                    what is still different from cleanup
```

There is also `git add -p`, which asks you for each piece whether you want it.
It works with whole lines, and here one line belongs to both changes. Then you
have to write that line yourself, the way it looks in between.

Write a first line for each commit that would have saved Lena her question.

Go on when `git diff cleanup` prints nothing.
