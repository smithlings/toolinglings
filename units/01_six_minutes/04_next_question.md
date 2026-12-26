# And then?

Put `user` and `sys` together and hold them next to the clock:

- nearly as much as the clock: the program was busy
- far less than the clock: it waited, for something or somebody
- more than the clock: it was busy on several cores at once

Each has its own next question:

- Busy: **with what?** Look at the running program again and again, and count
  where it is each time. That is what a sampling profiler does.
- Waiting: **for whom, and how often?** Look at a list of what it asks, with
  the time for each answer. A log can show that, or the network page in the
  tools of a browser.

`load` can do both, in a small way. `-where` looks at the program about 20
times while it runs, and counts. `-log` prints one line for each question to
the server. Try both with all three, `a`, `b` and `c`:

```
./load -where a
./load -log a
```

Which of the six answers help you, and which do not?

Then fill in the file `found.txt` in `work/01_six_minutes`. The last line asks
something about each of the three: would it be much faster if the server
answered at once? The way to the server stays as long as it is.

When it is filled in, in the folder of the course:

```
go run ./cmd/toolinglings check 01_six_minutes
```

The check does not know the answers. It measures all three again on your
computer, once with this server and once with one that answers at once, and
compares that with your file. That takes some seconds.
