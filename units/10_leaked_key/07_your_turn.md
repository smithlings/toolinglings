# Your turn

Work in `work/10_leaked_key`. The key first, then the check. This has to hold
afterwards:

- The old key opens nothing any more, and the board still shows the wind:
  `repo/scripts/forecast`. It reads the key from `repo/settings.local`.
- The new key is in no commit.
- `scripts/check-keys` is green for the repository as it is now, with the
  checksum in `downloads.env` and with everything that is in the history.
- It is red for a new key in any commit: in a new file, in `downloads.env`
  beside the checksum, in `settings.env`, and also when the next commit takes
  it out again and many others come after that. The keys of Gale begin with
  `dummy-`.
- Your changes are in a commit, because the server sees nothing else.

When the key is replaced and you come to the check, first make it red for the
old key. Then deal with what it shows, until it is green.

So the old key has to be dealt with, too. You may allow this one place, or
take it out of the history of your copy. If you allow something, make the hole
so small that nothing new fits through it. The manual of gitleaks describes
three ways: a comment in the line, a file with "fingerprints", and a list in
the settings. The comment helps only for commits from now on. For what is in
the history already, take one of the other two. If the check is red and you
cannot see why, add `--verbose`.

You may use Betterleaks instead. Its author wrote gitleaks before, and he says
that gitleaks will only get repairs for security from now on. Betterleaks
does not read a settings file or a list of known values by itself. You name
them in the command, see
[its manual](https://github.com/betterleaks/betterleaks#readme). It can also
ask a real service whether a key is valid. Do not use that here.

Then, in the folder of the course:

```
go run ./cmd/toolinglings check 10_leaked_key
```

It clones your `repo`, as the server would, and commits new keys there. That
takes up to a minute.
