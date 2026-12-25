# What we would do

An AI wrote these answers. Compare the reasons with yours.

**For the packages:** take `package-lock.json` out of `.gitignore`, and commit
the file. A tempting other way is to write `"plain-times": "1.2.0"` without the
`^`. That holds this one package. But plain-times asks for `plain-pad` with a
`^` of its own, and next month there is a new one. Only the lockfile knows them
all.

When it has a conflict, do not repair it by hand. Take one of the two versions,
run `npm install`, and it is whole again.

**For Node:** `"engines": { "node": ">=22" }` in `package.json`, and
`engine-strict=true` in `.npmrc`. In the first minute, Sam would have read:

```
npm error notsup Required: {"node":">=22"}
npm error notsup Actual:   {"node":"v20.19.0","npm":"11.19.0"}
```

Why 22 and not 21, when 21 can do it? Version 21 does not get repairs any more,
and nobody will test with it.

**For the settings,** two good answers disagree:

- "Commit it. There are only a few piers, and a wrong one hurts nobody."
  Simple, and it runs at once. But each pier then changes a file that Git
  watches, and one day somebody commits the Island.
- "Commit `settings.example.json`, and the README says: copy it." The usual way
  when there are passwords in such a file. One more step for Sam, and the
  example can get old without anybody noticing.

A third one: the program takes Mill Pier when there is no file, and says so.

**To Sam:** "You did nothing wrong. Please use Node 24, and I send you my
settings.json and commit the lockfile before lunch is over. Tell me about
everything else that is strange: you are the only one who can see it."
