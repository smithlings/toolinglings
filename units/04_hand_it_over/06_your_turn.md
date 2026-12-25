# Your turn, in four steps

Say you repair it. Change `tidy.sh` so that Dana can have it. It is still
started with `sh tidy.sh FOLDER`, and it still removes each file with the
`gone` that lies next to it. Leave the line that begins with `here=` as it is.

After each step, let the check look, in the folder of the course:

```
go run ./cmd/toolinglings check 04_hand_it_over
```

It looks at one step after the other, stops at the first that does not hold,
and says which one it is.

**Step 1, the folder.** With no folder, an empty name or a folder that does
not exist, nothing goes anywhere. It says what is wrong and ends with a code
that is not 0. Try `-` as well: there is no folder with that name, and `cd`
knows it all the same. An ordinary folder is tidied as before: all backups but
the three newest go. A folder may have spaces in its name.

**Step 2, the note.** Yusuf's `last-time` was meant to save work. Two folders
can be tidied one after the other, also when the names in them are the same.
And if the script is stopped in the middle and started again, it finishes the
work, or it says that it cannot, with a code that is not 0. You may keep the
note, move it or throw it out.

**Step 3, the names.** A backup is everything whose name ends with `.tar`. The
newest is the last one by name, whatever the date of the file says. A name may
have spaces in it, a `*`, or a `-` at the start. With three backups or fewer,
nothing goes. Other files never go.

**Step 4, the code.** If a file cannot be removed, the script does not end
with 0.

After the first two steps the script is already much safer than Yusuf's. If
you want to stop there today, that is fine: type `stop`, and the unit waits
for you. The next part shows answers for all four steps.

The check copies your script to other folders and starts it there. It uses a
`gone` of its own, which only writes names down, too. If it finds a word such
as `rm` or `mv` in your script, it does not start it at all. Only lines that
begin with `#` may have such a word in them.