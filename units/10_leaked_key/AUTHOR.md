# For authors. This gives the unit away

## What the learner asks next time

"Who else has it by now, and how do we make it worthless?" About a door code
in a chat, a lost phone, a house key that was copied. And: "has this check
ever been red?"

## When the tool is not worth it

No secrets near the project, a host that looks already, or nobody who reads
the result. Part 9 says so.

## What the check accepts and refuses

It asks the pretended service about the old and the new key. It clones `repo`
and commits new dummy keys there, then runs `scripts/check-keys`. Sound: a
fingerprint for the old place, a rewritten history, Betterleaks with its file
of known values. Wrong: looking only at the files, settings without
`useDefault` (as shipped), only the last commits, allowing all `.env` files, a
new history without a new key, a revoked key and a dark board.

`^` at the start of a pattern with `regexTarget = "line"` did not match in the
second line of a file. That is why the answer in part 8 has none.

The key is put together in `build/main.go` and in the check, so that no
complete one is in the course's own files. Parts of it are in the texts.

## What was tried, and what was not

Tried on Linux with gitleaks 8.30.1, Betterleaks 2.0.3 and git 2.47.3: all
answers, the texts, the examples in part 9. Nothing was
pushed to a host, so push protection was only read about. Not tried: macOS,
Windows, Docker.

## What is invented

The school, the people, Gale, its log, all keys. 203.0.113.77 is from a range
that is reserved for documents. The answers in part 8 were written by an AI.

## Sources and when they were checked

All read on 2026-12-25.

- [GitHub, removing sensitive data from a repository](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/removing-sensitive-data-from-a-repository),
  with the quotation in part 5.
- [GitHub, push protection](https://docs.github.com/en/code-security/concepts/secret-security/push-protection)
- [gitleaks](https://github.com/gitleaks/gitleaks), its page: the settings, the
  fingerprints, and the note that it is feature complete. The number of rules
  was counted in the default settings of 8.30.1: 222.
- [RFC 5737](https://www.rfc-editor.org/rfc/rfc5737), the address in the log.
- [Betterleaks](https://github.com/betterleaks/betterleaks), its page and its
  manual of the settings.
- gitleaks on installing and on pre-commit, and
  [actions/checkout](https://github.com/actions/checkout) for `fetch-depth`.
