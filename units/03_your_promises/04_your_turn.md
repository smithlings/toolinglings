# Your turn

In your folder there is a file `promises.txt` with four lines. Fill it in
first. Put one word after each colon, one of those in the brackets:

- What happens to a number with more than 8 digits? `refuse` it, `keep` it as
  it is, or `cut` it to 8 digits?
- What happens to a line such as `12a`?
- What happens to an empty line?
- If one line is refused, are the good lines printed all the same?

Not every choice fits the letter of the bank. For two of the four, both words
can be right. Think of Livia on the first of the month.

Then write the program. Call it `pad`, with the ending of your language:
`pad.sh`, `pad.py`, `pad.js`, `pad.ts` or `pad.go`. (`pad.sh` is started with
`sh`. If you need bash, begin the file with `#!/bin/bash`.) It reads lines from
its input and prints to its output, so that Livia can type, for example:

```
python3 pad.py < members.txt > for-the-bank.txt
```

These promises are the same for everybody:

- A good line comes out with eight digits. The order stays as it is, and a
  number that stands there twice comes out twice.
- Only the digits 0 to 9 make a number. `+5` and `1e3` are lines with something
  else.
- Zeros in front change nothing. `042` is the same member as `42`.
- What is refused is never silent. A message on the error output names the
  line or its number, and the program ends with a code that is not 0.
- If nothing is refused, it ends with 0.

An empty line that you skip is not refused. If `000000042` is too long or is
member 42, you decide. The check does not ask.

Try it with odd lines of your own. Then, in the folder of the course:

```
go run ./cmd/toolinglings check 03_your_promises
```

The check reads your promises, runs your program with good and with odd lines,
and compares. It does not look at your code.
