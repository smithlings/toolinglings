# What it does not do

- SQLite in the test and Postgres at work are two databases. They have
  different rules, for types and for what happens when two people write at once.
  Test with the one that you use.
- One guest at a time. Two box offices that swap the same seat in the same
  second are another question, and need another test.
- Our check broke six things. There are more, and it does not know them.

If your database is a server, a test can start one in a container and throw it
away afterwards. [Testcontainers](https://testcontainers.com) is a library for
that. It needs Docker, and we have not tried it here.

## When it is not worth it

A real database in the test is worth little when your program hardly asks it
anything, and much when the rules stand in the tables. A limit for coverage
is worth something as a warning: a number that falls by ten in one day has a
reason. It says nothing about the quality of the tests above it.

## In other languages

Python has SQLite built in, as `sqlite3`, and pytest is a common way to run
tests there. In Go, SQLite is a package that you add, and `go test -cover`
shows the coverage. We have not tried these for this unit. The questions are the
same, and so is the way to test a test: break the program.

## The idea

A test answers the question that it asks, and no other. Before you count your
tests, ask of each what would have to break for it to turn red.
