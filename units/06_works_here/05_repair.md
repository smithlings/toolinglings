# Your turn: a project that Sam can use

Work in `ferry`, and commit there. When you are done:

1. Somebody clones it, types the commands of `README.md`, and the screen shows
   the times of Mill Pier, as on your computer.
2. The same is true next month, when there are newer versions of all packages.
3. With Node 20, one of these commands stops, before the screen shows anything.
   The best one is the first, with a message that says why.

How you do it is your decision, also for `settings.json`. Is it a file for each
computer, or can everybody have the same one? Is there a value that is right
when there is no file?

Some facts:

- `npm install` in `ferry` writes a `package-lock.json` for the packages that
  you have in the folder now, the good ones.
- `npm ci` deletes `node_modules` and installs what stands in the lockfile. It
  never changes that file.
- The check types only what stands in `README.md` in a block with three
  backticks.
- `git status` does not show what `.gitignore` names. What Sam gets, you see
  only in a new clone.

Try it as Sam before you believe it:

```
rm -rf sam
git clone ferry sam
cd sam
```

Then, in the folder of the course (the check starts a shop of its own):

```
go run ./cmd/toolinglings check 06
```

There is no second Node here. The check only tells npm and your program that
this one is version 20.19.0.

After the questions on the next page come our answers.
