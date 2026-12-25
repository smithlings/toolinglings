# The word close
- kind: choose
- answers: replace it as text / write a script / let the editor rename it
- right: let the editor rename it
---
In a program in TypeScript, the method `close` of the class `Order` should be
called `finish`. A search for the word finds 900 places: windows that close,
files that close, a comment about shops that close early.

How do you do it?
---
A text search shows where the word stands, and you want the places where this
method is meant. An editor that knows the language can find those, and rename
only them. Then run the tests, because it does not see a name that is put
together while the program runs, or one in a settings file.

If the word were rare, like `finishOrderNow`, and stood in four files, a text
search would be as good. In a text that is no program, there is nothing for
the editor to understand.
