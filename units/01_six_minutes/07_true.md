# Seven years of slow loading

GTA Online is a game that had been out for seven years when, in 2021, somebody
who calls himself t0st wrote down why it took six minutes to load on his
computer. On the web he had found explanations: the game is so complicated,
and the way the players' computers are connected is bad.

He looked at the task manager. After the first minute, one core was fully busy
for four minutes. The disk did nothing, and the network nearly nothing. He
writes that he had expected a lot of reading from the disk or many questions
over the network.

He had no code either. So he let a tool look at the running program again and
again. The busy core was in two places:

- reading a text file of 10 MB in a clumsy way
- comparing each of about 63 000 entries with all entries before it, to find
  doubles. There were none.

He changed both in the running game:

| | loading time |
| --- | --- |
| before | about 6 min |
| only the comparing repaired | 4 min 30 s |
| only the reading repaired | 2 min 50 s |
| both | 1 min 50 s |

Two weeks later the maker of the game brought out an update that repaired it,
and paid him a reward.
[His report](https://nee.lv/2021/02/28/How-I-cut-GTA-Online-loading-times-by-70/)

The task manager told him which question comes next. It could not say what the
core was busy with. For that he needed the second tool, and on a program that
waits it would have said where, but not how often or how long each time.

## When you do not need any of this

- When nobody waits for the program. A job at night that takes six minutes and
  is ready by one o'clock can stay as it is.
- When somebody can be asked. "Since when?" and "what was changed that day?"
  are often quicker than a measurement.
- When you can write the time into a log at each step, because the code is
  yours. That is enough to see which step it is, for busy and for waiting.
