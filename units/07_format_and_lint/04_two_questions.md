# Two different questions

Look at the 31 remarks again. There are three kinds.

**How does it look?** 1, 2, 3, 18, 25, 26, 29, 30, 31. For these
there is one answer for the whole project, and it hardly matters which. A
program can give it and also make the change. Such a program is a
**formatter**. With one of them, no person has to say or read these remarks.

The long lines, 20 and 21, depend on the tool. Biome breaks them, `gofmt`
leaves them to you.

**Is there a mistake that has a known form?** 19. "The answer of `save` is
thrown away" can be seen in the code without knowing anything about boats. A
program that looks for such forms is a **linter**. It has many rules, each for
one form.

**Is it good?** 11 to 14, 17, 22 to 24, 27, 28. That needs somebody who knows
the project, and some of it is only taste.

What about 4 to 10, the numbers and the empty lines? A linter has rules for
these too. Whether you want them is the question of this unit.

## The ways, and what each costs

- **No tool.** Agree that a review does not talk about looks. It is free, and
  it holds as long as everybody remembers it. Nobody finds remark 19 earlier.
- **A page with rules for the project.** Somebody writes it, everybody reads it
  once, and a person still has to compare.
- **A formatter.** One evening, and one big change that touches every file.
  After that nearly nothing.
- **A linter with all its rules.** Quick to turn on. Then somebody has to read
  what it says, every day.
- **A linter with a few rules.** Somebody has to choose, and to say no.

A formatter and a linter answer different questions, so you need a command for
each. It can be the same program that does both.
