# And the numbers?

Look at the second and the fourth line of the table once more. The choir is in
a country where the day comes first, so 4.3.27 is in March. Node says April,
without a warning. For "4 march" two programs give an answer, and it is a
different one each time. Python says no seven times, because this function
reads only the forms of one standard, ISO 8601. For Livia, a no is better than
a wrong day.

Nobody can know whether 03/04/2027 is in March or in April. The letters do not
say it, and a better program cannot find it out. Somebody has to decide it, or
ask.

Now the four numbers. In bash, `printf '%08d\n'` puts zeros in front. This is
what it makes of them:

| typed | printed | a message? |
| --- | --- | --- |
| 42 | 00000042 | |
| 123456789 | 123456789 | |
| 12a | 00000012 | "invalid number" |
| (empty) | 00000000 | |

Member 12a gets the number of member 12. There is a message, but the number is
printed all the same, and in a list of 300 the message has scrolled away.

So the small chore has surprises, too. The difference is that this list ends
soon. A number can be too long or empty, or have something else than a digit
in it. Try to find a fourth. Then try to finish the list for the dates.
