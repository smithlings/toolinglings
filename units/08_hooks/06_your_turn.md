# Your turn

Change the hooks in `work/08_hooks`. You may keep lefthook, or use a script of
your own with `core.hooksPath`. With a script of your own, delete
`lefthook.yml`, or the two will get in each other's way. Leave `scripts/tidy`,
`scripts/draw` and the files in `tours/` as they are.

What must not get in:

- A time like `7.45` does not get into a commit. The hook may repair it or
  refuse it, as you like. This also holds for names with a space, and for a
  file of which only a part is staged.

And who must not be disturbed:

- What is tidy goes through, also when there is unfinished work in the same
  file on the disk. Deleting a file goes through as well.
- A commit has the files that you have staged and no others. What you did not
  stage stays on the disk as it was.
- `tours/Old Mole.txt` is untidy. Piet is still on the phone about it, so
  leave it alone. It must not stop anybody who works on something else.
- `scripts/draw` draws the plan of all piers. It must not run for a commit any
  more, but it still has to run before a push.

Four pages of lefthook's manual are enough:
[run](https://lefthook.dev/configuration/run/),
[glob](https://lefthook.dev/configuration/glob/),
[stage_fixed](https://lefthook.dev/configuration/stage_fixed/) and
[jobs](https://lefthook.dev/configuration/jobs/). A job for a push stands under
`pre-push:`, written like `pre-commit:`. After a change:

- `lefthook validate` finds a setting that is written wrong. A hook does not
  tell you, it leaves the setting out.
- `lefthook install`, because a new kind of hook needs a new script.
- Make a few commits, and look at them with `git show`.

A script of your own has to be executable (`chmod +x`), or Git leaves it out.
Windows does not need that.

Then, in the folder of the course:

```
go run ./cmd/toolinglings check 08_hooks
```

It works in copies of your repository, with a stand-in for `scripts/draw` that
does not make it wait. If there is a file with settings for lefthook, it
installs those hooks first, as a colleague would after cloning.
