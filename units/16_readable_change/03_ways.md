# What a reader needs

There are two questions in this commit, and they want to be read differently:

- **The new word.** Is it the same program as before? Nobody reads that line by
  line. One would like to see that nothing else happened.
- **The repair.** Is it right that somebody of 15 pays 3.00? That is one number,
  and somebody has to think about it.

Together, the first one hides the second one. What can you do?

| Way | It costs |
| --- | --- |
| 1. Write to Lena which line it is | a minute |
| 2. Leave the new word out | you do it again one day |
| 3. Show the change in another way | nothing, but only for her |
| 4. Make two commits of it | some minutes, more the first time |

The first one is often enough: when the change is small, and nobody will ask
again. But in a year somebody looks for the reason why 15 is a child, and
finds "Clean up". If the repair was wrong, nobody can take it back without the
new word.

The third one helps every reader. `git show` compares lines, and it can also
compare words:

```
$ git diff --word-diff main cleanup -- prices.txt | tail -n 6
# prices in cents
adult 550

[-kid-]{+child+} 300
[-kid_from-]{+child_from+} 4
[-kid_until 14-]{+child_until 15+}
```

Now one can see it. (With `--color-words` it has colours in place of the
brackets.)

For this unit, take the fourth way.
