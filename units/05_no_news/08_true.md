# Nobody heard of it

**GitLab, 2017.** An engineer had deleted the wrong database, and now they
needed the backup of the night. The place for it was empty. Each night a
program had tried to make the backup, with a version that was too old for the
database, and had ended with an error. For errors there was a mail. But the
mails did not meet a rule of the receiving server, and it refused them. "This
means we were never aware of the backups failing, until it was too late", they
write. They were lucky: six hours before, somebody had made a copy by hand,
for something else.

To the question why nobody had tried the backups, the report says: nobody was
responsible for it.
[GitLab's report](https://about.gitlab.com/blog/postmortem-of-database-outage-of-january-31/)

**The fifth way: it does not run.** Then no line of the script can say
anything. That happens without a mistake. GitHub, for example, can start a
job at a fixed time. In a public repository it switches such jobs off when
nothing has happened there for 60 days.
[GitHub on schedules](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#schedule)
A project that is finished and quiet has no check after two months, and the
last result was green.

Against that, only somebody outside helps, who expects a sign and notices that
it does not come:

- The script writes the day of the last good night where people look anyway,
  for example at the foot of the page for the staff.
- Another program on another machine expects a message each day, and calls if
  there is none.
- Somebody makes a mistake on purpose, twice a year, and waits for the mail.
  This one also finds a mail that is refused.

**In a project of your own**

1. Take one check that you have. In a copy, make the mistake that it should
   find. Start it as the server does, and type `echo $?` right after it.
2. Give it an empty folder, and then a name that does not exist. It should not
   end with 0 for either.
3. Search its script for `| tee`, `2>/dev/null` and `|| true`. Each of them can
   hide a failure. Is that wanted there?
4. Ask the person who gets the mail when the last one came.

**When this is too much**

- You start the check by hand and read what it prints.
- Nobody would do anything after the mail. Then switch the check off. A check
  that nobody listens to only makes people feel safe.
- Do not send a mail for each good night either. After two weeks nobody opens
  it, and then its absence is not noticed.
