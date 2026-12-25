# The parts of shell that you need

You do not have to know the shell for this unit. These parts are enough. The
last column says what happens without them.

For the folder, in step 1 of the next part:

```
LOOKS LIKE           DOES                              WITHOUT IT
"$1"                 the word after tidy.sh, whole     cut at each space
[ -z "$x" ]          is true if x is empty             nobody notices
[ -d "$x" ]          is true if x is a folder          cd takes odd names
[ ! -d "$x" ]        is true if x is not a folder
if A; then B; fi     does B only if A is true          B always happens
A || B               does B only if A has failed       goes on after a failure
echo WORDS >&2       says WORDS as an error message    silence
exit 2               ends at once, with the code 2     goes on
```

For the names and the code, in steps 3 and 4:

```
LOOKS LIKE           DOES                              WITHOUT IT
set -- *.txt         puts all names that fit in a list $(ls) cuts the names
$#                   how many are in the list
[ $# -gt 9 ]         is true if there are more than 9
shift                takes the first one off the list  $1 stays the same
while A; do B; done  does B as long as A is true       B happens once
COMMAND -- "$x"      says: no more options after this  -rf.tar is an option
x=1                  keeps a number for later          it is forgotten
exit $x              ends with that number             code of the last line
```

The list needs a try. Its names are sorted, and `$1` is always the first one
that is still in it:

```
$ (cd dana/archive; set -- *.tar; echo "$# $1"; shift; echo "$# $1")
5 year-2022.tar
4 year-2023.tar
```

If nothing fits, the list has one name in it, which is `*.tar` itself. And
`set --` throws the old `$1` away, so look at the folder first.
