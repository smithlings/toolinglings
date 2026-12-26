# Working on a unit

```
go run ./cmd/toolinglings list
go run ./cmd/toolinglings start 01
```

The first command takes longer, because Go builds the runner. It was half a minute here. A part
of a name is enough, here the number. `go run ./cmd/toolinglings help` lists all commands.

`start` shows the unit one part at a time and waits for Enter.

- When it asks you something, it names a file in `journal/`. Write your answer there, save, and
  press Enter. A few words are enough, and `skip` goes on without.
- The files you work on are in `work/`, in a folder with the name of the unit. Nothing
  overwrites them. To begin a unit again, give that folder another name.
- Stop with `stop` or Ctrl+C. The same command goes on from there.

## Check your work

```
go run ./cmd/toolinglings check 09
```

This tries out what your files do, in a copy. It does not compare them with ours, so your
solution may look quite different. Once the check passes, or you type `skip`, `start` shows the
answers of the unit.

A check knows some good answers and some tempting wrong ones. If it refuses something that you
think is right, you may be right. It also cannot see whether a tool was a good idea.

## Install the tools

Some units need a tool that you may not have. This says which one, what it is for, how large it
is and under which licence, and then it asks you:

```
go run ./cmd/toolinglings setup 09
```

- After a "yes" it fetches one fixed version, compares its checksum, and puts it into the folder
  `.tools` of this course. It does not need `sudo`, and it installs nothing outside of that
  folder. (npm also keeps a copy of what it has fetched in its own cache.)
- If you have the tool already and its version fits, yours is used.
- `setup 09 --remove` deletes it again.
- Without the tool you can still read the unit. `check` then says "not run".

Only `setup` uses the network, and Go or npm if they have to fetch themselves. What a unit says
about a tool was true for the version that `setup` fetches.

## With Docker

**Untested.** If you would rather not install Go, this should work in the folder of the course:

```
docker run --rm -it -v "$PWD":/course -w /course golang:1.27 bash
```

It has no Node, so units that need Node do not work there, and it may leave files that belong to
`root`.
