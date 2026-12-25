# Two answers that disagree

An AI wrote them. Both pass, with this for the drawing:

```
pre-push:
  jobs:
    - name: draw
      run: ./scripts/draw
```

**Repair it, and stage the repair.**

```
pre-commit:
  jobs:
    - name: tidy
      glob: "tours/*.txt"
      run: ./scripts/tidy {staged_files}
      stage_fixed: true
```

One line more than before. Mila writes 9.15 and never hears about it again,
which is right for something that has only one correct form. The price: the
commit has something that you have not seen. For a colon in a time nobody
minds. For a tool that changes the meaning of a program, somebody should. n8n
does it this way for the form of its code.

**Only look, and stop.**

```
      run: ./scripts/tidy --check {staged_files}
```

Nothing changes behind your back, and Mila learns to write 09:15. The price:
she has to tidy up, stage and commit again, and she will ask why a computer
that knows the answer makes her type it.

**Those that look right and are not**

- `./scripts/tidy {staged_files} && git add tours` stages the whole folder.
  The commit then also has the file on which you had only begun.
- `./scripts/tidy --check tours/*.txt` looks at all files. Now everybody waits
  for Piet and the Old Mole.
- A script with `$(git diff --cached --name-only)` reads the disk, and cuts
  `North Pier.txt` into two names.

Joost was right to be annoyed, but what he did had a price that he did not
see. Now a commit takes a moment again. Tell him that. A rule that he must not
use `--no-verify` could not be checked by anybody.
