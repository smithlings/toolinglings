# Two files that never met

These are the release notes that Noor read:

```
$ git-cliff --latest 2>/dev/null
## v2.4.0

### New

- Print two labels side by side

### Repaired

- Round 0.125 kg up
```

This is what was really in that version:

```
$ git log --oneline v2.3.0..v2.4.0
18ffbcf ci: Build on two machines
8f0967b fix(weight): Round 0.125 kg up
89ce50c chore!: Read labels.toml instead of labels.ini
c3cc025 chore: Update the PDF library to 4.1
8c6e166 feat: Print two labels side by side
```

So Noor missed nothing, and Karel did mark it. The messages follow a
convention that many projects use, called
[Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/). Each
begins with a type. A `!` before the colon says that something breaks for the
people who use the program. A last paragraph that begins with
`BREAKING CHANGE: ` says the same. Both may stand with any type.

Two files work with these messages:

- `scripts/check-message` looks at each message when somebody commits.
- `cliff.toml` tells `git-cliff` which commits go into the notes.

Read both now. Each is short, and each does what its author wanted. Then try
in `work/09_changelog` what the first one lets through:

```
git commit --allow-empty -m "stuff"
git commit --allow-empty -m "chore!: Need Windows 11"
git-cliff --unreleased
```

`--unreleased` shows the notes for the next version.
