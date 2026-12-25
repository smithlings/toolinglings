# Break it on purpose

Before you write anything, try the last one of these ways. In `seats.ts`,
change the price of the first two rows from 30 to 3, and run `npm test`.

```
$ sed 's/? 30/? 3/' seats.ts > cheap.ts; diff seats.ts cheap.ts
26c26
< 	return seat.startsWith("A") || seat.startsWith("B") ? 30 : 20;
---
> 	return seat.startsWith("A") || seat.startsWith("B") ? 3 : 20;
```

You can do that in your editor. The tests stay green, and the coverage is the
same as before. A guest would pay 3 euros for the first row.

Change it back. If you made the file `cheap.ts`, delete it.

This takes a minute, needs no tool and works in every language. Do it with
the line that you would least like to be wrong.
