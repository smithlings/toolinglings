# toolinglings

Small exercises that teach you the basics of learning how to find, put together and build
your own tools and suite.

Everything you see here is built on what I have come to learn personally through the hard way.
The exercises here are made in a way that you will look at a problem (without too much guidance), learn what the implications are, before attempting it.

You will not know these tools well afterwards, that only comes when you work with them a lot more.

## Start

You need [git](https://git-scm.com/install) 2.28 or later, [Go](https://go.dev/doc/install)
1.27 or later, and a text editor. You do not have to know Go.

```
git clone https://github.com/smithlings/toolinglings && cd toolinglings
go run ./cmd/toolinglings start 01
```

The units do not build on each other, so begin with whatever annoys you at the moment. The
[list of units](guides/units.md) says what each one is about and what else it needs.

## Known Issues

- It has only been run on Linux. On Windows, use Git Bash, which comes with git. macOS,
  Windows, the checks on GitHub and Docker are untested.
- Parts that you have not reached are ordinary files in `units/`. `AUTHOR.md` and `check/` in
  the folder of a unit give everything away. Please be honest with yourself.
- An AI wrote all of the units, also the answers that you compare yours with. No experienced
  developer has checked them yet.

## Guides

- [Units](guides/units.md)
- [Working on a unit](guides/usage.md): answers, checks, installing the tools, Docker
- [Writing a unit](guides/writing-units.md), for contributors
- [Sources](CREDITS.md)

## Licence

MIT. See [LICENSE](LICENSE). The tools have their own licences, and `setup` names them.
