# Who reads the promises?

The four lines were useful before there was a program. They made you decide.
They are useful afterwards, too, if they stand where somebody finds them: in
the text that `pad --help` prints, or in the first lines of the file. In two
years Livia has gone, and somebody asks: "It does not print anything, is it
broken?"

The check for this unit is made from the promises. You could have such a test
of your own: one good line, one odd one for each promise, and what has to come
out. For a program this small that is ten lines.

**In a project of your own**

1. Take the smallest program that somebody else starts, too. Write its promises
   as the first lines of the file, one line for each odd case.
2. Next to it, make a file `in.txt` with one good line and one odd line for each
   promise. In `want.txt` write by hand what has to come out.
3. `sh pad.sh < in.txt | cmp - want.txt` says nothing if both are the same, and
   ends with 1 if they are not. Put your program in place of `sh pad.sh`.
4. Put this line where the project runs its other tests. Then change one digit
   in `want.txt` and see that it complains.

**When this is too much**

- You use the program once, now, and you look at each line that comes out.
- A mistake shows at once and costs nothing.
- The program finds out what you want while you play with it. Then the
  promises come later, but before somebody else gets it.

**When it is not enough**

A promise says what the program does. It does not say if that is what Livia
needs. Nobody has asked her yet what she does when three numbers are missing.
