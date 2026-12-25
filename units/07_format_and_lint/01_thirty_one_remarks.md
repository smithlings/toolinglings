# Thirty-one remarks

A kayak club lends boats. At the desk stands a small program: somebody types
a name and a boat, and the screen says "Booked". Mia has changed it, so that
it shows the price too. Jonas has read her change and left 31 remarks:

```
 1  desk     two spaces here, we use tabs
 2  desk     a space after the comma
 3  desk     here too
 4  prices   I would give the 9 a name
 5  prices   and the 17
 6  prices   and the 25
 7  prices   what is 19? The hour when we close? Give it a name
 8  prices   21 as well
 9  prices   an empty line before return, please
10  main     an empty line before return, please
11  store    I would call this path and not file
12  store    "name" is a bit short
13  desk     book, or makeBooking?
14  prices   closes could go into a file of its own
15  store    comments should end with a full stop
16  store    this one too
17  main     printing directly is not nice, use a logger
18  desk     the spaces again
19  desk     what does the screen say when the saving fails?
20  store    long line
21  store    long line
22  prices   July and August could be a list
23  prices   I like hours < 3 better than hours <= 2
24  desk     "Booked:" or "Booked for"?
25  desk     spaces one line further down too
26  desk     and the spaces in the last line
27  main     an example in the comment would be nice
28  prices   seats before hours?
29  desk     a space after "name,"
30  desk     and after "boat,"
31  desk     a space is missing
```

It took Jonas an hour, and Mia an afternoon. She has answered every remark.
Most of the answers are "done". One is: "It has never failed so far :)"

Your copy, as it was before the review, is in `work/07_format_and_lint`. It is
there twice, in Go and in TypeScript. Take the language that is closer to
your work. You need only one of them, and the texts show both.

Also taught in: Golings 26_tooling/10_choose_settings, Golings
26_tooling/09_review_lint_fixes, typescriptlings 29_tooling/03_team_lint,
typescriptlings 29_tooling/12_review_lint_cleanup. There you start from a tool
and its findings. Here you start from people who read code.
