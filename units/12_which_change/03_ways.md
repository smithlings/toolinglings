# Five ways to look

One of the 29 changes took the link away. You can find it like this:

| Way | It costs |
| --- | --- |
| 1. Read the list of messages | two minutes |
| 2. Search in the changes for a word | a minute |
| 3. Do not search, repair the page of today | understanding the program |
| 4. Halve by hand: look at the commit in the middle | about five looks |
| 5. Let Git halve, with a script that looks | writing the script |

Each of them can fail:

1. The message does not say it.
2. Nobody touched the line that you search for.
3. You undo something that was done on purpose.
4. You cannot say for sure whether a commit is good or bad.
5. The script gives a wrong answer, and nobody notices.

Read the list with `git log --oneline march..main`. Then search for the
address:

```
$ git log -G "form.html#trial" --format="%s"
Friendlier words for the trial lesson
The site of the school, with our own small program
```

Two changes touched the link. One made it, the other gave it new words, and
after both of them it was still there. The text is not the place where it got
lost.

You could now read the program, and with a small one that is a good idea. Here
you go the last way, because it also works where you do not understand the
code. The tool is `git bisect`, and it is a part of Git.
