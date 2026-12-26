# Then the check

This has been running on the server since Thursday:

```
$ cat repo/scripts/check-keys
#!/bin/sh
# The server runs this for every push. It fails when there is a key in here.
cd "$(dirname "$0")/.." || exit 2
exec gitleaks dir . --no-banner
```

On Thursday it was red at once: `leaks found: 2`. Joris looked at one of the
two, and on Friday he added this file. Since then, the check is green:

```
$ cat repo/.gitleaks.toml
title = "windboard"

[[allowlists]]
description = "the checksum of the chart is not a key"
regexes = ['''4c3fe083094aac832cd739a7bc66db72''']
```

He had a good reason for that one. `downloads.env` holds the checksum of a
chart, which looks like a key and is public. The tool complained about it, and
he told it not to. What else did it stop saying on that day? Take the file
away for a moment and run the check again:

```
cd repo
mv .gitleaks.toml ../
scripts/check-keys
gitleaks git . --no-banner --verbose
mv ../.gitleaks.toml .
cd ..
```

(`gitleaks dir` reads the files on the disk. `gitleaks git` reads the
commits. `--verbose` shows what was found. The first one also finds the key in
`settings.local`. Git ignores that file, so the server does not have it.)

gitleaks comes with more than 200 rules. A `.gitleaks.toml` of your own takes
the place of all of them, unless it says that it wants to keep them. The words
for that are in the part "Configuration" of
[its manual](https://github.com/gitleaks/gitleaks#configuration). Joris's file
has no rule, so the tool looked for nothing and said "no leaks found".
