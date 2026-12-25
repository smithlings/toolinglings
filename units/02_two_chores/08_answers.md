# Three answers that do not agree

An AI wrote them. None of them is marked as the best one.

**A. Numbers: what the language has. Dates: do without.**
The numbers need one line, `padStart` or `zfill`, and a check in front of it:
only digits, not more than eight. Everything else is an error that Livia sees.
The field in the form becomes a date field, `<input type="date">`. The browser
shows a calendar, and the program always gets year, month and day in the same
order.
[MDN](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/input/date)
The 300 old answers stay with Livia, who has typed most of them in already.

The program behind the form still has to look at what arrives. And somebody
should ask Livia which of the 300 she needs at all.

- What it costs: "after Easter" cannot be written into such a field. There has
  to be a second field for remarks, or people call.
- I would change my mind if the dates came from letters or mails, where nobody
  can put a date field in front of people.

**B. Numbers: the same. Dates: a package, and a person.**
The package reads what it can, with the day first, because the choir is in a
country where people write it like that. Next to each date Livia sees what was
typed. She only has to correct.

- What it costs: something to update, and the wrong dates that look right. She
  must really look.
- I would change my mind if she stopped looking after two weeks.

**C. Numbers: written by hand. Dates: three forms, written by hand.**
We read `2027-03-04`, `4.3.2027` and `4.3.27`. All others go back to the
person: "Please write it like 4.3.2027." No date is ever guessed.

- What it costs: about 30 lines and their tests, and people who are annoyed.
  Somebody will ask for a fourth form.
- I would change my mind when the fourth one is wished for.

For the numbers the three nearly agree: the chore is small, and one can see
its end. For the dates they do not.
