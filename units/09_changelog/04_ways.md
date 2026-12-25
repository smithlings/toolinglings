# What do we want to stop?

The missing line in the notes of 2.4.0 can be typed by hand today, and it
should be: Noor's shops need it now. The question is what stops the next one.
Whoever breaks something says so in one place, and the readers look in
another. Nothing compares the two.

Four ways, with what they cost:

**A. No tool.** Before each release, one person reads the list of commits and
writes the notes by hand. Good notes come from this, because a person knows
what the reader needs. It costs perhaps half an hour for each release, and it
rests on that person having the time and thinking of it. For a program with
two releases a year this can be the best way.

**B. A note beside each change.** Whoever changes something also adds a small
file with a sentence for the users, and a tool puts the files together.
[towncrier](https://github.com/twisted/towncrier) works like that. Its page
names pytest and pip among the projects that use it.
[Changesets](https://github.com/changesets/changesets) does it for packages in
JavaScript and TypeScript. It costs a file for each change, and somebody who
asks for it when it is missing. The sentence is written for the users from the
start.

**C. Notes from the commits, and both files agree.** You have this now, without
the agreement. It costs little for each change. But a message is written for
colleagues, in a hurry, and the notes are only as good as the messages.
[git-cliff](https://git-cliff.org) and
[release-please](https://github.com/googleapis/release-please) do this.

**D. The list that the host makes.** GitHub can
[write notes](https://docs.github.com/en/repositories/releasing-projects-on-github/automatically-generated-release-notes)
from the merged pull requests. It costs nearly nothing, if you work with pull
requests and give them good titles. It does not mark what breaks, unless you
label it.

These four are not the only ones, and none of them is right for everybody.
