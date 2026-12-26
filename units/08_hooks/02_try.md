# See it happen

Each of the four has typed this once, after cloning. Do it too, in
`work/08_hooks`:

```
lefthook install
```

It writes one small script for each kind of hook into the folder `.git/hooks`
of this repository, here only `pre-commit`, and a note for itself. It changes
nothing outside. The script starts lefthook, and lefthook reads
`lefthook.yml`. `lefthook uninstall` takes the scripts out again.

This is what the screen at North Pier shows, and so did Mila's visitors see
it. It sorts the lines as text:

```
$ scripts/screen "North Pier"
08:30 Ferry to the island
10:00 Harbour round
14:00 Harbour round
9.15 Seals, in good weather
```

Now add a boat with the same mistake, and commit it:

```
echo "7.45 Coffee boat" >> "tours/North Pier.txt"
git add tours
git commit -m "North Pier: add the coffee boat"
```

<!-- test: lefthook install -->
<!-- test: echo "7.45 Coffee boat" >> "tours/North Pier.txt" -->
<!-- test: git add tours && git commit -m "North Pier: add the coffee boat" -->

Read what lefthook prints. Both jobs have passed, and the first says
`tidied: tours/North Pier.txt`. And the screen?

```
$ scripts/screen "North Pier"
08:30 Ferry to the island
10:00 Harbour round
14:00 Harbour round
7.45 Coffee boat
9.15 Seals, in good weather
```

Look around before you go on: `git status`, `git diff`, and the files
`lefthook.yml` and `scripts/tidy`.
