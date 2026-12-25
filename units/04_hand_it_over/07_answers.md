# Answers

An AI wrote these. All of them pass the check.

**The shell keeps the names whole.**

```
here=$(cd "$(dirname "$0")" && pwd) || exit 1
if [ ! -d "$1" ]; then
	echo "usage: tidy.sh FOLDER. There is no folder '$1'" >&2
	exit 2
fi
cd -- "$1" || exit 1
set -- *.tar
code=0
while [ $# -gt 3 ]; do
	sh "$here/gone" -- "$1" || code=1
	shift
done
exit $code
```

`set -- *.tar` makes a list of the names, sorted, and no name is ever cut into
pieces. `--` says that no option comes after it, so a file called `-rf.tar` is
a name. The note `last-time` is gone. Without it the script looks at the
folder each night and finds nothing to do, which costs nothing.

**It says that it cannot.** Another one writes "begun" into a note in the
folder and "finished" at the end. If it finds "begun", it stops: "the last run
did not finish, please look." That is right when going on could do harm.
Somebody then has to come and look.

**It is not given away.** This one is not checked. If Dana's program can keep
three backups by itself, that is better than any script: its makers look after
it, and Yusuf can go on holiday, too.

`[ ! -d "$1" ]` is true for an empty name as well, and for a missing one.

**What looks right:**

- Only `cd -- "$1" || exit 1`. For the shell, `cd -` means "the folder in which
  I was before". So `sh tidy.sh -` tidies a folder that nobody has named.
  Without the `--`, a `-P` leads home in the same way.
- `set -eu` at the top. This is good advice, and it helps with a missing
  argument and a wrong folder. It does nothing for the name with spaces.
- Quotes around `$folder` and `$file`. In many shells `cd ""` then stays in the
  folder where you are, and `cd --` leads home. And `$(ls ...)` has cut the
  names into pieces before the quotes come.
- The note before the work. If somebody stops the script after the first file,
  the note says "nothing new", tonight, tomorrow, and until the next backup.

**What is still open.** A folder that is really called `-` still leads to the
folder before. Type `./-` for it. A name with a line break is safe in the
first answer. In one that reads the output of `ls` line by line it is not. And
all of them believe that the newest name is the newest backup.