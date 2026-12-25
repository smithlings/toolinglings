# For authors. This gives the unit away

## What the learner asks next time

"What does my check say when there is nothing to check?" It applies to every
script whose result somebody believes: a red test because the server was down,
a green one because no test ran.

## When the tool is not worth it

When the log or a search tells it, when the fault comes and goes, when there is
no good commit. Part 7 says so. Part 3 puts reading the log first.

## What the check accepts and refuses

It runs the learner's script in a clone: on the tag march, on a commit that does
not build, on the newest one, and on the broken one again, so that the pages of
the commit before are in the folder. Then it lets git bisect run use it. It
never reads the script. ANSWER may be the subject or the number of the commit,
and it does not matter how it was found.

Sound: `clean_folder`, `either_name`, and `still_searching`, where the learner
has forgotten `git bisect reset`. Wrong: `broken_is_bad`,
`page_from_before` (no look at the build), `only_the_new_name`,
`words_of_the_link`, and `old_page_stays`. The last one was meant to be a sound
answer of ours. The check found that the old page lessons.html was still there.

## What was tried, and what was not

Everything here with git 2.47.3 and Go 1.27.5 on Linux. Not tried: Windows with
Git Bash, macOS. `--reset-when-found` of newer versions is not used, because
older ones do not know it.

## What is invented

The school, all people, the history. The answers in part 6 were written by an
AI.

## Sources and when they were checked

- https://git-scm.com/docs/git-bisect for the exit codes and `skip`. It advises
  to keep the script outside of the repository. Here it lies in the folder and
  is not committed, so a checkout leaves it alone. Read on 2026-12-25.
