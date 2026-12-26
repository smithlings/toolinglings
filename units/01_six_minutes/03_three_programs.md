# Three programs that look the same

The whole start of Nora's program is too long for an exercise. Here are three
small programs, which take a few seconds each. In a second terminal, in the
folder of the course:

```
cd work/01_six_minutes
./load a
./load b
./load c
```

(On Windows it is `.\load.exe a`.) From outside you cannot tell them apart:

```
loading the parts ...
ready, 120000 parts
```

For each of them somebody would say "it must be the network", and it is not
true for each of them.

In bash and zsh, a word in front of the command tells you a little more. Try
it with all three:

```
time ./load a
time ./load b
time ./load c
```

You get three times. `real`, which zsh calls `total`, is what the clock on the
wall says. `user` and `sys` are how long a processor core worked for the
program. (PowerShell has no such word. The task manager shows there whether a
core is busy, but we could not try it.)

Write the numbers down. One of the three is different from the others. What
does it do while you wait, and what do the others do? Do not read the code of
`load` in the folder of the unit. At work you do not have it either.
