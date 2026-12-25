# Answers

An AI wrote these, and they pass the check. For the script, both have

```
exec gitleaks git . --no-banner
```

and for the checksum this in `.gitleaks.toml`:

```
[extend]
useDefault = true

[[allowlists]]
description = "checksums are public"
regexTarget = "line"
regexes = ['''CHART_KEY_SHA256=[0-9a-f]{64}''']
```

**Allow the one place.** The old key is worthless, so its place in the history
may be known. gitleaks prints a fingerprint for each thing it finds: the
commit, the file, the rule and the line. In `.gitleaksignore`:

```
# revoked on 9 November
1fa84f822700cf4435a6cd4b81df10f6e68424ea:settings.env:generic-api-key:1
```

Nobody has to clone again. The key stays readable, and somebody will ask about
it one day. The comment answers that.

**Take it out of the history.** Then nothing has to be allowed, and nobody
asks. In your copy it takes one command:

```
git filter-branch --index-filter \
  "git rm --quiet --cached --ignore-unmatch settings.env" -- --all
```

Git warns that there are better tools for that. It also keeps the old commits
under another name, `refs/original`, so `scripts/check-keys` stays red in your
own folder and is green in a new clone. In a public repository it takes a day
of telling everybody, and it would not have helped the school.

We would take the first here.

**Those that look right and are not**

- Only repairing `.gitleaks.toml` and keeping `gitleaks dir`. A key that was
  committed on Monday and taken out on Tuesday is not on the disk.
- Looking at the last few commits only, with `--log-opts=-3`. It is quicker,
  and somebody will push four.
- Allowing every file that ends in `.env`. That is where the keys are.
- Allowing whatever begins with `dummy-`, or switching the rule off.
- A new history, while the old key still works. The stranger goes on using it.
