# What was there to find

**The key (6) is not gone.** Emil has deleted the line, and the history still
has it:

```
$ git log -S dummy- --format="%as %an: %s"
2026-06-08 Emil: Take the key out of config.js
2024-09-02 Emil: The website of Harbour Radio
$ tail -n 3 docs/stream.md

It is the same one since the station began. Only Marit can make a new one, on
the website of the provider. It takes two minutes, and then the studio needs
it, too.
```

The README says: "Everybody can read this repository." So anybody can send in
place of the studio, today. The word "done" in the list is wrong. (More about
this in the unit `10_leaked_key`.)

**Sunday evening (3) has a test, and the test is red.** Nobody sees it:

```
$ grep -A 5 "not ok" notes/server-log.txt
00:35  not ok 3 - sunday evening
00:35    expected: 'Night Harbour'
00:35    actual:   'Jazz with Ove'
00:36  tests failed: 1. The step may fail, going on
00:36  put the archive of old shows together
08:07  put the site online
$ git log -S continue-on-error --format="%as %an: %B"
2026-09-28 Emil: The new colours have to go online today

A test is red. I look at it tomorrow.
```

"Tomorrow" was eleven weeks ago. In November Emil repaired the show by hand, and
in December the same mistake came back. The next one will come, too. (See
`15_always_green`.)

**The nine minutes (5)** are not the tests. They take two seconds. The archive
of old shows takes seven and a half minutes, each time, and it does not have to
run with each change.

**The spaces (2):** 26 of 31 comments. A formatter does that in an hour. But
look at "Shows that last three hours": seven comments about spaces, and the
wrong Sunday was in the same change.

**Two days (1):** three things are missing in `docs/setup.md`, and Tilda has
already written them under it. On 10 January, two more people read it.

**31 packages (7)** are two packages, and what they bring along. There is no
known danger in them.

**Release notes (4) and the build tool (8):** nothing in the notes says who
would be better off. **The phone (9)** is the only wish that listeners would
notice.
