# Four ways to be silent

A program can tell its caller very little when it ends: one number, the exit
code. 0 means "good". What the others mean, each program decides. `grep`
makes a difference that is easy to overlook:

```
$ grep -q Easter shop/prices.txt; echo $?
1
$ grep -q Easter no-such-file; echo $?
grep: no-such-file: No such file or directory
2
```

1 means "I have looked, and it is not there". 2 means "I could not look". The
[standard](https://pubs.opengroup.org/onlinepubs/9799919799/utilities/grep.html)
says: 1 for no line, more than 1 for an error. For `if`, both are the same:
not 0.

**1. It has not looked.** In spring the folder `pages` got the name `site`.
Since then `grep` has ended with 2 each night, and `if` has taken that for
"not there".

**2. It said so, and somebody made it silent.** `2>/dev/null` throws the
message of `grep` away. Somebody once put it there because something annoyed
him.

**3. It said no, and the next one said yes.** A chain of programs with `|` has
the code of the last one. `tee` could write its file, so all is good:

```
$ false | tee /dev/null; echo $?
0
```

**4. It has looked at nothing.** If `prices.txt` is empty, `prices.sh` finds no
wrong price, which is true. It ends with 0.

There is a fifth way, and no line in the script can help against it. Do you
see it? It has to do with the machine that Ilse wants to save.
