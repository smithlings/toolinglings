# Your turn: a script that looks

Make a file `look.sh` next to `go.mod`. It looks at the commit that is in the
folder at that moment, and it answers with the number with which it ends:

| Exit code | Git takes it as |
| --- | --- |
| 0 | good: the link is there |
| 125 | cannot be tested: Git tries a commit nearby |
| 1 to 127, but not 125 | bad: the link is gone |
| any other | the search stops |

Each line of the file is a command, just as you would type it. The script ends
with the exit code of its last command, or with the number after `exit`. These
parts can help:

```
go run .            makes the pages, and ends with 1 if that fails
grep -q WORDS FILE  prints nothing, ends with 0 if it finds the words
A || B              does B only if A has failed
A && B              does B only if A went well
rm -rf FOLDER       deletes a folder, and is content if there is none
exit 125            ends the script at once
```

Do not commit `look.sh`. The older commits would not have it. There, the shell
ends with an error, and Git takes that for bad.

Before you let Git use it, try it yourself on commits whose answer you know:

```
git checkout march
sh look.sh; echo $?
git checkout main
sh look.sh; echo $?
```

After the first command, Git prints a long note about a "detached HEAD". Nothing
is broken. It only means that you look at an old commit and are not on a branch.
`git checkout main` brings you back.

Then the search. Git wants a bad commit first and then a good one:

```
git bisect start main march
git bisect run sh look.sh
git bisect reset
```

(In PowerShell or cmd, a script like this needs Git Bash, which comes with Git
for Windows. We have not tried it there.)

Look at the change that Git names, with `git show` and its number. Does it
explain what Ines sees? If it does not, do not believe the search. Ask yourself
on which commit your script gave a wrong answer. `git bisect log` lists all its
answers, until you type `git bisect reset`.

**What to hand in:** `look.sh`, and a file `ANSWER` with the first line of the
message of the commit that took the link away. Then, in the folder of the
course:

```
go run ./cmd/toolinglings check 12
```

It tries your script on commits that it knows, and then lets Git search with
it. It does that in a clean copy of the repository. So it can say something
else than your terminal: in your folder there may still be an old `public/`,
with pages of another commit.

After the questions on the next page come our answers.
