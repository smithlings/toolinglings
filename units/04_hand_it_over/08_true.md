# Three true stories

**An empty variable.** In January 2015 somebody moved the folder of Steam, a
program for games, to another disk and started it. Afterwards everything that
belonged to him was gone, also on the disk with his copies. The script had
this line in it:

```
rm -rf "$STEAMROOT/"*
```

If `$STEAMROOT` is empty, it says `rm -rf "/"*`. The quotes are all there, and
they do not help. In the discussion somebody looked up how the variable was
filled: with a `cd` into the script's folder, and the name of that folder. If
that fails, it stays empty. Above the line there was a comment: "Scary!"
[The report](https://github.com/ValveSoftware/steam-for-linux/issues/3671)

**The wrong server.** On 31 January 2017 an engineer at GitLab wanted to empty
the folder of a database on the second server. He was on the first one. When
he noticed it, he stopped the command within a second or two, and about 300 GB
were gone. Among the repairs that GitLab names is a small one: the prompt in
the terminal now shows more clearly on which server you are. What happened
with their backups is in the next unit.
[GitLab's report](https://about.gitlab.com/blog/postmortem-of-database-outage-of-january-31/)

**One of ours.** In one of the courses beside this one, a command clears up
after an exercise. It read the number of a program from a file and ended that
program. But the file was from an earlier day, and the computer had given the
number to another program by then. So it ended one that was not its own. A
reviewer found that before anybody had the course. He had tried it with an old
file.

In each of the three, somebody trusted a thing that is nearly always true: a
variable has something in it, I am where I think I am, the note is from today.

**When this is too much work**

- You run it yourself, once, and look at the list before you delete.
- What it removes can be made again in a minute.
- There is a setting that does it. Then do not write a script at all.
