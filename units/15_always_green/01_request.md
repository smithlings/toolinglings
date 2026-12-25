# Green for three weeks

In a small town, a board at the bus stop shows when the next bus leaves. You
and Priya look after the program. On Friday she writes:

> At night the board said "24:10". The driver laughed, my neighbour missed the
> bus. The strange thing is: there is a test for exactly that, and it is red on
> my computer. But the server has been green for three weeks. Why do we have
> it, then?

"The server" is GitHub Actions: whenever somebody shares a change, GitHub is
supposed to start the checks of the project on a fresh computer. Green means
that all is well. What it has to do stands in `.github/workflows/check.yml`.

Your copy is in `work/15_always_green`. You need Node for this unit, and one
small tool. In the folder of the course:

```
go run ./cmd/toolinglings setup 15
```

At the end it prints a line that begins with `export PATH`. Type it into a
second terminal, go to your copy there, and see what Priya sees:

```
$ npm ci --silent
$ npm test 2>&1 | grep -E "^ +(actual|expected)"
    actual: '24:10',
    expected: '00:10',
```

Now read `check.yml`. Nothing has to be repaired yet.

(The town, the bus and Priya are invented. So is the tool `plain-lint`, which
lies in `vendor/`, so that nothing here needs the network.)

Also taught in: Golings `15_packages_modules/08_first_only_in_ci`,
typescriptlings `29_tooling/13_first_slow_pipeline`. There, the server is red
or slow. Here it is green, and that is harder to notice.
