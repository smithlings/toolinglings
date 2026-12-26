# The hook was green

Four people look after the tours of a small boat company. Each pier has a text
file, and a screen at the pier shows what is in the last commit. On Sunday
Mila writes to the others:

> On Saturday nobody came to the seals. The boat goes at a quarter past nine,
> and on the screen it stands at the very bottom, below the one at two o'clock.
> People saw "08:30, 10:00" and went for a coffee. I wrote 9.15 and not 09:15,
> yes. But we have the hook for exactly that! It ran, it said "tidied", and
> it was green. What is it for, then?

And Joost answers:

> I did not know that it still runs. It takes most of a minute, so I always
> commit with `--no-verify`.

A hook is a program that Git starts by itself, here before each commit. This
repository uses lefthook to look after its hooks. You have a copy in
`work/08_hooks`. Open a second terminal in the folder of the course:

```
go run ./cmd/toolinglings setup 08_hooks
cd work/08_hooks
```

`setup` says what lefthook is and asks before it fetches it. It ends with a
line that begins with `export`. Type that line, too. Without lefthook you can
read this unit, and you can solve it with a script of your own.

(The boats and the people are invented.)

Also taught in: typescriptlings 29_tooling/07_long_files. There you write the
check that a hook runs. Here the check is right, and what happens around it is
not.
