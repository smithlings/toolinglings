# What did the tests ask?

A test is a question to the program. Look at which ones were asked.

**The test for `swap`** asks: does it do the right thing with a store that
accepts everything? The stand-in is a small object that behaves like the
database, only quicker. When somebody puts Ben on A1, it writes Ben over Ida
and is content. The real table has a rule: one row for each seat. It refuses
at the moment when two people are on A1, even if the next line would have
cleared that up.

The stand-in knows only what Tom knew when he wrote it. To build the rule in,
he would have had to think of it first.

**The test "everything runs"** asks nothing. It calls each function and does
not look at what comes back. It was written on a day when the limit was at 88
percent and the build was red. The search for a free seat stops one seat too
early. The test ran through that line and said nothing.

The number 94 is true. It says that 6 percent of the lines did not run in any
test, and that the others ran.

## The ways, and what each costs

- **No test, and a look at the screen.** Fine for a script. Eva is the test
  here, and she has a queue.
- **A stand-in for the database.** Quick, and good for questions about your own
  code: prices, or what happens when the database is away. It answers nothing
  about the database.
- **The real database in the test.** It knows the rules that you forgot. With
  SQLite that is one line and takes milliseconds. With a server such as
  Postgres you have to start one, and somebody looks after that.
- **A limit for coverage.** Cheap, and it shows code that no test touches at
  all. As a goal for people it is easy to reach without a single question.
- **Break the program and see whether a test turns red.** By hand it costs a
  minute for each line. Tools do it for whole projects and take long. It is the
  only one of these that tests the tests.
