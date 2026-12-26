# What programs say to that

We gave the eight lines to three programs that were there anyway. Nothing was
installed for it. That was on 25 December 2026, with Node 26.15.1, with GNU
`date` 9.7 as it comes with Linux, and with Python 3.13.5.

| typed | Node, `new Date` | `date -d` | Python, `fromisoformat` |
| --- | --- | --- | --- |
| 2027-03-04 | 4 March 2027 | 4 March 2027 | 4 March 2027 |
| 4.3.27 | 3 April 2027 | an error | an error |
| 03/04/2027 | 4 March 2027 | 4 March 2027 | an error |
| 4 march | 4 March 2001 | 4 March 2026 | an error |
| 31.2.2027 | Invalid Date | an error | an error |
| next Friday | Invalid Date | 1 January 2027 | an error |
| after Easter | Invalid Date | an error | an error |
| 1.4. or 1.5., ... | Invalid Date | an error | an error |

Compare them with your own list. Which of the three would you like to have
behind Livia's form?
