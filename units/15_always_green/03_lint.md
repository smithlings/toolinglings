# Two more things to look at

**A tool for workflows.** `actionlint` reads the files in `.github/workflows`
and looks for mistakes:

```
$ actionlint .github/workflows/check.yml; echo "exit code $?"
exit code 0
```

It finds nothing, and it is right: every line does what it says. The tool finds
a wrong name, a missing part, an unsafe use of somebody's text. It cannot know
that a test is allowed to fail only because somebody wanted a report. It is
worth having, and it does not answer Priya's question.

**The word lint.** A lint tool reads a program and looks for things that are
often a mistake. Here, people say "lint" in four places. Try each of them:

```
$ npx --no -- plain-lint src; echo "README: exit code $?"
plain-lint: 0 found
README: exit code 0
$ sh hooks/pre-commit; echo "hook: exit code $?"
hook: exit code 0
$ (npx --no -- plain-lint src || true); echo "server: exit code $?"
plain-lint: 0 found
server: exit code 0
$ npm run --silent lint; echo "package.json: exit code $?"
test/next.test.js:5: use const or let in place of var
plain-lint: 1 found
package.json: exit code 1
```

(The hook is a script that Git can start before each commit. This one only asks
whether the program can be read at all.)

(`npx` starts a tool that is installed in the project. Always with `--no`: if
the tool is not there, npx may otherwise fetch and start whatever has that name
on the internet. After the `--`, everything belongs to the tool. Without it, npm
keeps options such as `--write` for itself.)

Three places are content, and the fourth one is not. If Priya says "lint is
green" and you say "lint is red", both of you are right.
