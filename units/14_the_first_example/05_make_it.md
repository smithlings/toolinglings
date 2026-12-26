# Make it

What has to be true at the end:

1. The call that Noor copied is gone from the documentation.
2. There is still an example, and it belongs to the function. A reader finds
   it there.
3. `checks.txt` has a command after `docs:`. It ends with 0 now.
4. The same command stops the build when the example is no longer true. So
   when somebody swaps the arguments again, when the function suddenly gives
   a day one week later, and also when somebody writes a wrong day into the
   example.
5. The code of the function stays as it is. It is right.

Whether your command also makes the page is up to you. The check tries all this
in copies, which takes up to a minute.

```
go run ./cmd/toolinglings check 14_the_first_example go
go run ./cmd/toolinglings check 14_the_first_example typescript
go run ./cmd/toolinglings check 14_the_first_example python
```
