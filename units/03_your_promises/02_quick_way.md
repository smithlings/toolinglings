# The quick way

Your files are in `work/03_your_promises`. Open a second terminal there. This
is what a first list from Livia looks like:

```
$ cat members.txt
42
7
10815
042
300
```

Many would write one line in the shell and be done. Here it is in a file:

```
$ tail -n 1 quick.sh
while read -r n; do printf '%08d\n' "$n"; done
$ sh quick.sh < members.txt
00000042
00000007
00010815
00000034
00000300
```

Eight digits in each line, no error, and the bank would take it. Compare the
fourth line with the list before you go on.

One more:

```
$ echo 123456789 | sh quick.sh
123456789
```
