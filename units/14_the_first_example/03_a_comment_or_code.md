# A comment, or code?

The page is made from the comments in the code. That is a good idea: the words
stand next to what they describe, and whoever changes one sees the other.
Programs for that are `go doc`, TypeDoc for TypeScript and pdoc for Python.

But they copy the words. None of them knows whether an example is true.

So the question is: **what runs the example?**

## The ways, and what each costs

- **No example.** Then nothing can be wrong in it, and Noor has to read the
  code. For a function that nobody outside uses, that is fine.
- **Somebody reads all examples before each release.** It costs an hour, and
  people see what they expect to see.
- **An example that is a test.** It stands on the page, and it runs with the
  tests. It costs a little form: the answer has to be written so that a program
  can compare it. Go and Python have this built in. In TypeScript you have to
  put it together.
- **Tests for the function, as you have them.** They are needed anyway. But
  they did not help here. They tested the function, and the function was
  right.
