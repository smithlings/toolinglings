# Nobody told us

Your small team makes `labelpress`, a program that prints the labels of 40
farm shops. On Monday morning Noor writes, who looks after the computers of
the shops:

> Since your version 2.4.0, the labels in eleven shops come out without the
> shop's name. It took me the whole Saturday to find out why. The program does
> not read `labels.ini` any more, it wants a `labels.toml`. I do read your
> release notes, every time, before I let the shops update. There was not one
> word about it. Did I miss something?

Karel, who made that change, is surprised: "I marked it as a breaking change.
It is in the commit, with the exclamation mark. The hook let it through."

You have a copy of the repository in `work/09_changelog`. This unit uses one
tool, which writes your release notes. Open a second terminal in the folder of
the course. The first command says what the tool is, and asks before it fetches
it:

```
go run ./cmd/toolinglings setup 09_changelog
cd work/09_changelog
```

`setup` ends with a line that begins with `export`. Type that line, too. If
you would rather not fetch anything, go on without it: the texts show what the
tool prints.

(The shops, the people and `labelpress` are invented. The fault is not: two
courses beside this one had it. More about that later.)

Also taught in: typescriptlings 29_tooling/08_choose_changelog and
29_tooling/09_choose_commit_rules. There you write both programs yourself.
Here both exist, and each of them works.
