# Five ways

"Write it or take a package" sounds like two ways. There are more. Look which
one yours is.

**It is there already.** Many languages can do small things without a package:
`"42".padStart(8, "0")` in JavaScript, `"42".zfill(8)` in Python. Nobody has
to look after that but the makers of the language. It costs a look into the
manual.

**Write it.** Then it does what you want, and only that. You look after it,
also in two years, and you alone find its mistakes. For passwords and
encryption this is not one of the ways, however few lines it has.

**Take a package.** Then many others find the mistakes, and somebody else
repairs them. You get the decisions of its author, too. The Python package
dateutil, for example, takes the month first in a date like 01/05/09, unless
you say `dayfirst=True`.
[Its manual](https://dateutil.readthedocs.io/en/stable/parser.html) says so,
and you have to read it to know. A package can also bring other packages,
and the next version can do something else.

**Copy a small piece,** with its licence and with a test. Then nobody changes
it without you. Nobody repairs it without you, either.

**Do without.** Does somebody need it at all? Can the question be asked in
another way, so that the chore is gone?

Four questions to hold next to your decision. None of them is "how many
lines?".

1. Can you write down all odd cases now? Or does the list grow while you
   write?
2. Who makes the rules: you, or others who change them?
3. What happens if it is wrong once, and who notices?
4. Who looks after it when you are not there?
