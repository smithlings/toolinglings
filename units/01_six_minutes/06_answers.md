# What we measured

This is from our computer, on 2026-12-25. Yours has other numbers.

| | clock | busy | `-log` | what helps |
| --- | --- | --- | --- | --- |
| a | 3.9 s | 3.8 s | 1 question, 22 ms | other code |
| b | 3.0 s | 0.0 s | 1 question, 3023 ms | a faster server |
| c | 3.1 s | 0.1 s | 150 questions, 20 ms each | fewer questions |

**a is busy.** `-where` found it in `isKnown` 23 times out of 23. For each
part it reads the whole list, to see if the part is in there already. A
faster server changes nothing.

**b waits once, for long.** Here Nora's company would be right: the server
thinks for three seconds. Before you pay for a faster one, somebody should ask
what it does in that time.

**c waits 150 times, for a moment each.** The server answers at once, and the
time is lost on the way. A faster server cannot shorten the way. One question
for 150 parts can.

So "it is the network" was wrong for a. For b and c it was nearly right, and
would still have led to two different bills.

The wrong tool gave no error. `./load -log a` says that one question took 22
ms. That is true, and it explains nothing about four seconds. For b and c,
`-where` says the same thing twice:

```
looked 20 times, and the program was here:
  askServer  20 times
```

It knows where the program waits. It does not show that it waited once for b
and 150 times for c. If you get such an answer, go back to the question.

## What you did not look at

{{not asked 02_gate_first_look}}

Nora's program is like a. 25 percent looks like little to do. With four cores
it is one core that is fully busy and three that do nothing, and more than one
the program does not use. The network is quiet. The faster server would cost
1080 euros a year, and she would wait as long as before.

She could have told you nearly all of it. The list is two and a half times as
long, and the start takes six times as long. If each part is compared with all
the others, that fits: 2.5 times 2.5 is a little more than 6.
