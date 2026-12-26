# Look

The file is gone from the disk. Is it gone from the history?

```
$ git -C repo log --oneline -- settings.env
af67cb7 Remove the key, it was in here by mistake
1fa84f8 Show the wind on the board
$ git -C repo show 1fa84f8:settings.env | cut -c 1-22
GALE_API_KEY=dummy-0a7
```

Femke's commit says that the file is not needed from now on. The older one
still has it, because that is what a history is for. Whoever has cloned the
repository since Monday has it too.

Gale can show whether somebody has used it:

```
$ service/gale log
2026-11-02 to 11-08   school, Lakeside     336 questions
2026-11-05            203.0.113.77           1 question
2026-11-05 to 11-08   203.0.113.77      41,208 questions
```

Somebody tried the key on Thursday, once, and has used it ever since. The
school pays. That would be the same if Femke had deleted the commit itself.

So these are two different jobs. **The key** is known to strangers, and only
Gale can make it worthless. **The check** has let it through, and it will let
the next one through. The key cannot wait until tomorrow.
