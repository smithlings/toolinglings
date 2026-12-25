# In your own project

Without our `setup`. Tried in an empty project on Linux, on 25 December 2026,
with oasdiff 1.46.0
([its own page](https://github.com/oasdiff/oasdiff/blob/main/docs/INSTALL.md)).
One of these two, for a project with Go or with npm:

```
go install github.com/oasdiff/oasdiff@v1.46.0
npm install --save-dev --save-exact @oasdiff/oasdiff@1.46.0
```

The first puts it into the folder `bin` of `go env GOPATH`. The second is found
by the scripts in `package.json`. The smallest `openapi.yaml` worth a check:

```yaml
openapi: 3.1.0
info: { title: Tool library, version: 1.0.0 }
paths:
  /loan:
    get:
      responses:
        "200":
          description: The loan
          content:
            application/json:
              schema:
                type: object
                required: [back]
                properties: { back: { type: string } }
```

**You need no `released.json`.** Commit the file, and give each release a tag.
oasdiff can read the old file out of Git:

```
git tag v1.0.0
oasdiff breaking --fail-on ERR v1.0.0:openapi.yaml openapi.yaml
```

After each release, the new tag goes into this line. If the tag is missing, it
stops with an error. A build server often fetches no tags. In GitHub Actions,
`fetch-depth: 0` at `actions/checkout` gets them.

**The other question, drift,** depends on what makes your file. If a program
prints it, compare as in part 7. If you write it by hand, only a test that asks
the server can tell you.

**See it fail once.** Write `back_on` for `back`, in both places, and run it.
`echo $?` has to say 1.

**What stays silent:** now take the line `required: [back]` out, commit, and set
a new tag. Change the name again: 0, also with `--fail-on WARN`. A field that
was never promised may go away. So name in `required` what the others need.

**A colleague** with npm types `npm ci`. With Go, the `go install` line belongs
in the README, because nothing in the project remembers the version.

**To get rid of it:** `npm uninstall @oasdiff/oasdiff`, or delete the program.
The file and the tags are good without it.
