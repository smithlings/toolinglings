# Two questions, not one

**Do the file and the server say the same?** When they do not, one of them is
wrong. This is called drift. It happens in both directions: somebody changes
the server and forgets the file, or writes into the file what the server was
going to do.

**May this change reach Karim?** Here the file and the server can agree
perfectly and the app still breaks. On Friday, Sanne could have changed the
name in both. Then there is no drift at all, and the date is just as invalid.

So the second question compares something else: the file of today with the
file that Karim has. In your folder that is `released.json`.

Some changes are harmless and some are not, and it is not always the big ones.
Say for each what happens to an app that knows only the old file:

1. An answer gets one more field, `note`.
2. The field `name` is now called `title`.
3. People may keep a tool for 28 days, no longer 14.
4. People may keep a tool for 7 days, no longer 14.
5. The app has to send `days`. It could leave that out before.

Write your five answers down. Ours are at the beginning of the next part.

## The ways, and what each costs

- **No tool.** One person changes both sides on the same day. That is often
  the case when one team owns the app and the server, and then you need
  neither the file nor a check.
- **Ask in the team before each change.** It works as long as everybody knows
  what counts as a change. The person who found `back_on` clearer did not.
- **Write the file by hand, and look at it in each review.** Free, and after a
  few months nobody knows whether it is still true.
- **Make the file out of the server's code.** The server here can do that:
  `go run . describe` prints it. Then the file always fits the server, also
  when the server has a mistake.
- **A check in the build.** For drift, compare the file with the server. For
  the other question, compare it with the released one. Somebody has to
  decide what happens when it is red.
