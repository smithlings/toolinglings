# Since Tuesday
- kind: choose
- answers: read all 40 changes / try the one in the middle / undo all 40
- right: try the one in the middle
---
The sum in a report has been wrong since this week. On Tuesday it was right,
that is sure. Since then there have been 40 changes, by five people. One
command shows in ten seconds if the sum is right.

What do you do?
---
Try the state in the middle. If the sum is right there, the mistake came
later, and 20 changes are out. After six tries at most you have the one, in a
few minutes. `git bisect` keeps count for you.

Reading wins if one of the 40 is called "Change the sum in the report". It
also wins if each try takes an hour, or if the command says something else
each time. There is [a unit about this](../units/12_which_change/01_request.md).
