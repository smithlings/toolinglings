# No hits
- kind: choose
- answers: search for a word that must be there / take it out
- right: search for a word that must be there
---
In a project with 4000 files you want to take out the function `oldPrice`, if
nobody uses it. You search all files for the name. The answer comes at once:
no hits.

What do you do next?
---
You know where the function is written, so there is at least one place with its
name. No hits at all means that the search has not looked there: a wrong
folder, a mistyped name, or a tool that leaves out some files because a list
tells it to. Search for something that must be there. If that is not found
either, repair the search first.

With exactly one hit, the function itself, you would be a step further. Then
the question would be whether something builds the name out of pieces.
