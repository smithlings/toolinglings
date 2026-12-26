# What it does not do

- It does not look at behaviour. If the server suddenly gives the day in
  another time zone, the file stays the same. Both commands are green.
- `describe` knows the names and the types. Which status codes the server
  really sends was typed in by hand, in `describe.go`. A test that asks the
  server is the only thing that sees that.
- oasdiff has an opinion about what is harmless, and it may not be yours. We
  took the answer for "somebody else has the tool", 409, out of the file. The
  command above said nothing. `oasdiff changelog` shows it, as information.
- Karim's app may lean on something that no file promises, such as the order of
  the tools.

## When it is not worth it

The app and the server are in one project, and are always delivered
together. Then change both in one commit, and let a test go through both. The
file, too, is worth its trouble only when somebody else reads it.

## In other languages

The file is the same for all of them, and so is oasdiff. What differs is where
the file comes from. Some write it first and make code out of it. Others make
it out of the code, as here: FastAPI in Python does so without being asked.
In both cases the two questions stay.

## The idea

Something that you have promised to somebody else is not yours to tidy up.
Compare with what they have, not with what you had yesterday.
