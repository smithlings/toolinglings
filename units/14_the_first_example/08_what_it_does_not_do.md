# What it does not do

- It does not make an example useful. One with `foo` and `bar` passes every
  check.
- The words around it are not checked. "From day on" may stand there for years
  after somebody has changed that.
- An example that needs today's date, a network or a password cannot run like
  this. Give it a fixed day, as here, or leave it out and say what is missing.

## When it is not worth it

For code that only your own team calls, a good name and one test are often
enough. It pays where strangers copy: a library, an API, the commands in a
README. For the last one, a script that runs these commands in an empty folder
does the same job. The commands in this unit that begin with a `$` are tested in
that way.

## Making the page

| Language | One way to make it |
| --- | --- |
| Go | `go doc -http` (needs the network once); pkg.go.dev for public code |
| TypeScript | TypeDoc |
| Python | pdoc, Sphinx |

`go doc` and TypeDoc were used for this unit. With pdoc we made one page and saw
what we expected: it showed Noor's example and had nothing to say about it.

## The idea

People copy the first thing that looks as if it works. So let the thing that
they copy be the thing that your build runs.
