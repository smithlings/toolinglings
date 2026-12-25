# Two sound answers, and five that look right

An AI wrote these.

**All or nothing.** It reads all lines first. If one is bad, it prints no
number at all, only messages. Livia has an empty file, and even if she
overlooks the message, the bank cannot get half a list.

**The good ones, and a message.** It prints each good line at once. Livia gets
297 of 300 numbers and three messages, and can repair the three. But the file
on her disk looks finished. If she overlooks the message, three members do not
pay this month, and nobody knows.

We would take the first for the bank and the second for a list that only Livia
reads. Somebody who knows Livia may decide otherwise.

**These look right:**

- `printf '%08d'`. It reads 042 as an octal number and prints 00000034. That is
  another member, who then pays for two. A test with 42, 7 and 300 does not
  find it.
- `int(line)` in Python or `Number(line)` in JavaScript. Both say yes to more
  than digits: for Python `1_000` is a number and `+5` too, for JavaScript
  `1e3` and `0x1f`. Each would become some member's number.
- Cutting to eight digits. The lines have the right length, and 123456789 and
  923456789 have become one member.
- A message without a code. A person sees it, a program that calls yours does
  not.
- "Not printed" as a promise, in a program that prints as it reads. When the
  bad line comes, the good ones before it are already out.

**The list never ends completely.** The check does not try these two:

- A file that comes from Windows has a sign at each line end that you cannot
  see. For some programs `42` is then something else than digits.
- In Python, `isdigit()` also says yes to a small raised 2, as in "m2", and to
  the digits of other scripts. The bank wants 0 to 9.

If you have an answer for them, write it into your promises, too.
