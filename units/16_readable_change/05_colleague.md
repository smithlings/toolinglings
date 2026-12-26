# In the meantime, Omar

Lena has said yes to both of your commits within five minutes. But Omar was not
idle, and his branch `wednesday` begins at the same place as yours:

```
$ git log -1 --format="%an: %B" wednesday
Omar: Wednesday is cheaper for kids

The town pays the rest, from June to August.
```

He does not know your new word yet, and he does not know about the 15. Both
changes are right, and the pool wants both of them.

Make a branch `both` that begins at `split`, and bring in his change:

```
git switch --create both split
git merge wednesday
```

Git stops, because some lines were changed by both of you. `git status` names
the files. In each of them stand both versions, one under the other:

```
    <<<<<<< HEAD
    how it is on your branch
    =======
    how it is on Omar's branch
    >>>>>>> wednesday
```

That is not a choice between two answers. Write the lines as they have to be
when both changes are true, and take the three marks out. Then:

```
git add --all
git commit
```

(`git commit` opens an editor with a message that is good enough. If you want
to begin again, `git merge --abort` brings you back.)

**When you are done**, no price is lost, on Wednesday and on other days,
whether somebody is 3, 10, 15 or 40. The paper for the desk in `docs/` is right,
too, and nothing in the whole folder is called kid any more. Look at it with
your own eyes first. Then, in the folder of the course:

```
go run ./cmd/toolinglings check 16
```

It looks at `split` and at `both`, and starts the program after each commit.

After the questions on the next page come our answers.
