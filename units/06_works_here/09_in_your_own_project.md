# In your own project

All of these lie in the top folder, and all of them are committed.

**With npm:**

- `package.json` says which Node the project needs. Take the oldest version that
  you really use somewhere:

```json
"engines": { "node": ">=22" }
```

- `.npmrc`, next to it, with one line. Without it, npm only warns:

```
engine-strict=true
```

- `package-lock.json`. `npm install` writes it.

**With Go:** `go.mod` and `go.sum`. The line `go 1.27` in `go.mod` is the oldest
Go that will do. An older one gets a newer one by itself, or it stops.

**See that it works.** Is everything in Git? This has to print three names:

```
git ls-files package.json .npmrc package-lock.json
```

Then make it red once. Write `">=99"` in place of `">=22"` and type `npm ci`. It
has to stop with "Unsupported engine". Put it back, clone the project into an
empty folder, and do there what your README says, and nothing else.

**What stays silent:** a line in `.gitignore`. If it names `package-lock.json`,
everything works for you, `git status` is clean, and the others get other
versions. The `.npmrc` in your home folder is the same kind of trap: it holds
only for you.

**What a colleague notices:** nothing, if the version of Node fits. If not, npm
says which one is needed. After you have changed the packages, everybody has to
type `npm ci` again, so tell them.

We tried this with Node 24 and npm 11, and with Go 1.27, on Linux.
