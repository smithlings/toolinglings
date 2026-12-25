# What it does not catch, and when to do without

We tried a few things with gitleaks 8.30.1:

- `KITE = "dummy-..."` with a real-looking key is not found, and `KITE_API_KEY`
  with the same one is. The rule for keys of unknown services looks at the
  name beside them.
- `DB_PASSWORD=summer2026` is not found. Betterleaks 2.0.3 does find it.
- A key with the word "fake" in it is not found, because the rule has a list
  of words that make it look away. That is why ours say "dummy".
- A key that comes in while somebody merges two branches and solves a conflict
  is in the merge itself. `gitleaks git` does not look there. With
  `--log-opts="--all -m"` it does.

So green means "nothing that I know the shape of". Red comes late: when the
server looks, the key has been pushed already. Then you do what you did today.
A check before the commit, as a hook, is earlier, and everybody can skip it.
Some hosts stop a push with a known kind of key. GitHub does it for
[public repositories](https://docs.github.com/en/code-security/concepts/secret-security/push-protection),
unless you switch that off.

Better than all of this is a key that is not worth much: one that only reads,
that works from one address, or that ends after an hour. A limit on the bill
helps as well.

**When it is not worth it**

- There is no key anywhere near the project.
- Your host looks already, and you have seen it work. Then a second one only
  gives you a second list of false alarms.
- Nobody will look at what it says. A check that is red for weeks teaches
  everybody to look away.
