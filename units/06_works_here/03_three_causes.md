# Three causes, three places

**1. Another version of a package.** `package.json` asks for
`"plain-times": "^1.2.0"`. The `^` means "1.2.0 or any later 1.x". You installed
it in the spring, and Sam did today:

```
$ grep version ferry/node_modules/plain-times/package.json
  "version": "1.2.0",
$ grep version sam/node_modules/plain-times/package.json
  "version": "1.3.0",
```

Version 1.3.0 writes a dot in place of the colon. By the usual rules a 1.3.0
should not break anything. The author thought that it did not.

**2. Another version of Node.** The program calls `Object.groupBy`, and that is
only in Node 21 and later. Nobody has written down which Node it needs.

**3. A file that only you have.** `settings.json` says which pier the screen
belongs to. Git was told to look away:

```
$ cat ferry/.gitignore
node_modules/
settings.json
package-lock.json
```

The reason for the first cause is there as well. npm writes down in
`package-lock.json` exactly which versions it has installed. The next one who
installs gets the same ones, also the packages of the packages. Somebody took
that file out:

```
$ cd ferry && git log -1 --format="%an, %as: %B"
Kai, 2026-05-11: Leave out package-lock.json

It only makes conflicts.
```

That is true. But without the file, Sam gets other versions than you.
