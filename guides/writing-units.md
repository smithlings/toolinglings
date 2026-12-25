# Writing a unit

A unit begins with something that hurts, and ends with a learner who can say
which tool answers it, what the tool costs, and when to do without.
`units/09_changelog` is a complete one. Copy its shape, not its sentences.

Before you write a line, finish this: "After this unit, somebody who works on
something quite different will ask: ..." If the answer names a tool, look for
the question behind it.

## The folder

```
units/09_changelog/
  01_request.md               a text
  02_gate_first_look.md       a gate, because its name starts with gate_
  02_gate_first_look.facts.md what the learner is told for each ticked box
  ...
  AUTHOR.md                   for authors, never shown by the runner
  practice/                   the learner's starting files
  build/main.go               makes what cannot be shipped, such as a history
  check/main.go               looks at what the learner did, by trying it
  check/main_test.go          tries the check on stored answers
  check/testdata/sound/NAME/  an answer that has to pass, two or more
  check/testdata/wrong/NAME/  a tempting one that must not pass
  check/testdata/wrong/NAME.txt   words that the check has to say about it
  tools.json                  the tools, with version and checksum
  npm/                        package.json and package-lock.json, if needed
```

Only the texts and `AUTHOR.md` are always needed. A unit without `practice/`
and `build/` has no `check/`. The number of the folder gives the order.

`start` copies `practice/` to `work/09_changelog/`, once, and then runs
`build` on that copy. The learner works there. The runner never writes there
again, and a check works on a copy of it.

## The texts

1. The problem as somebody meets it: a message, a red build. No tool is named.
2. The learner sees it happen in `work/`, and writes down a first idea.
3. The question behind it: what do we want to know, or to stop?
4. The ways, one of them "no tool", each with its cost and with who looks
   after it.
5. A decision, and the work.
6. What the tool does not catch, and when it is not worth having.
7. The idea in one or two sentences, with the learner's first answers.
8. "In your own project", for a unit with a tool, at most one screen: how the
   tool gets in without our `setup`, the smallest file that works, how one sees
   that it works, the trap that stays silent, what a colleague has to do after
   cloning, and how to get rid of it. Try every line in an empty repository.

Rules:

- What the check wants stands in a text, in words, before the learner starts.
  It must not name the repair.
- In some units the right answer is to do without.
- If another course teaches it too, a paragraph near the top begins with
  `Also taught in: Golings 26_tooling/07_find_regression`. `verify` looks the
  names up when that course lies next to this one. It has to be a new problem
  in a new setting, and somebody who did the other one still has to think.
- "Most projects use X" needs a link to where that can be seen. Without one it
  is not written.
- Simple words, short sentences, ASCII, no line wider than 80 characters. A
  person in a story has a name and something to lose.
- Facts have a source in `CREDITS.md`. Only the owner of that file changes it:
  put your sources in `AUTHOR.md`, and say so.
- An answer that an AI wrote says so.

The part that sends the learner to the check has the line
`go run ./cmd/toolinglings check 09_changelog` in it. There the runner stops:
Enter goes on only after the check was content once, and `skip` goes on
without. So this line stands in one part only, and all answers come after it.

A gate is a file with one `## ` heading for each question. Lines with `>` are
your help, all others are the learner's. A unit has one to three gates.

| Line | What it does |
| --- | --- |
| `<!-- pick 1 to 2 -->` in a gate | one or two boxes such as `- [ ] people` |
| `<!-- date -->` in a gate | wants a date, and `due` shows the answer then |
| `<!-- date or words -->` in a gate | a date, or words if none is needed |
| `{{first 02_gate_first_look}}` in a text | the learner's first answers |
| `{{not asked 02_gate_first_look}}` in a text | facts of the other boxes |

Every gate has to be shown again with `{{first ...}}` in a later text. A gate
with boxes can have a facts file with the same boxes as headings.

`AUTHOR.md` has these headings, each with something under it: "What the
learner asks next time", "When the tool is not worth it", "What the check
accepts and refuses", "What was tried, and what was not", "What is invented",
"Sources and when they were checked" (with a date such as 2026-12-25).

## Commands in a text

A line that begins with `$ ` in a block is run by the tests in a fresh copy of
the practice files, one after the other, and the text has to show the same
output. What the learner does by hand stands in a comment, and the tests run
it without comparing: `<!-- test: rm notes.txt -->`.

```go
func TestTexts(t *testing.T) { kittest.Blocks(t, "", 2, "git-cliff") }
```

The 2 is how many commands there have to be at least, and the last words are
the tools they need.

## The check

It asks what the learner's files DO. It never compares a settings file with
ours, because there is more than one sound answer. It wants two things: the
bad case is stopped, and the good one still gets through.

```go
func main() { kit.Main("09_changelog", check) }

func check(c *kit.C) {
	c.Need("git-cliff")     // without it the check ends as "not run"
	dir := c.Copy()         // a copy of the learner's folder
	r := c.Run(dir, "git-cliff", "--config", "cliff.toml")
	c.Must(r.Code == 0, "git-cliff writes the notes", r.Out)   // or stop here
	c.Expect(strings.Contains(r.Out, "x"), "the notes have x") // or go on
}
```

| Call | What it does |
| --- | --- |
| `c.Expect(ok, what, seen...)` | one line; `what` is true when `ok` is |
| `c.Must(ok, what, seen...)` | the same, and stops when it is not |
| `c.Need(name)` | the path of a tool from `tools.json`, or "not run" |
| `c.Run(dir, name, args...)` | what a command printed, and its code |
| `c.Shell(dir, line)` | the same for a line of `sh` |
| `c.Copy()`, `c.Temp()` | a copy of the work, an empty folder |
| `c.Fail(err)` | the check itself is broken, not the learner |

`seen` says what happened, never how to repair it. Commands do not see the
learner's Git settings. There is no network in a check, and nothing may depend
on speed or luck.

The test is one line for each track:

```go
func TestAnswers(t *testing.T) { kittest.Answers(t, check, "") }
```

It makes the practice files and wants "not yet" for them. Then it lays each
folder of `testdata` over a fresh copy. An `apply.sh` in such a folder is run
there afterwards, for answers that are commands. When a tool is missing, the
test is skipped, so run `setup` before you believe a green test.

## Tracks

When the tools belong to a language, `practice/` has only the folders `go/`,
`typescript/` and `python/`, or some of them. Then the learner types
`check 07_format_and_lint go`, `c.Track` is `go`, `c.Dir` is that folder, and
the stored answers are in `testdata/go/sound` and `testdata/go/wrong`. The Go
one needs its own `go.mod`, or it becomes a part of this course.

## A history

`build/main.go` makes a repository, with fixed names and dates, so that the
hashes are the same everywhere:

```go
func main() {
	kit.Build(func(r *kit.Repo) {
		r.Write("a.txt", "one\n")
		r.Commit("Ines", "2026-09-08", "Add a")
		r.Git("tag", "v1.0")
	})
}
```

`r.Script` writes a file that can be started. `kit.BuildIn("repo", ...)` makes
the repository in a folder of the work. `Commit` takes everything in the folder, also what came from `practice/`.

## Tools

`tools.json` is a list. Each entry has `name` (as it is typed), `kind`, `why`,
`page`, `min` and `ask` (the arguments that print the version). `track` ties
it to one track. `instead` names another tool of the list that this one can
replace, so that a learner may say no to it.

| kind | What it is |
| --- | --- |
| `download` | one program, plain or in a .tar.gz or .zip |
| `npm` | installed with `npm ci` from the folder named in `folder` |
| `own` | something we do not install, such as Node; only looked for |

`download` and `npm` also have `version`, `license` and `size`. `min` such as
`2.14` accepts 2.14 and later, and not 3. With a `+`, as in `22.18+`, it
accepts all later ones. The checksum of a file is the one that the project
publishes, or that GitHub shows for it. Look at it yourself.

`setup` asks before each tool, puts it into `.tools/bin`, and `--remove` takes
it away again. If two units use the same tool, both entries are the same. A
learner's own tool is used when its version fits. The npm kind makes a link,
which was not tried on Windows.

## Drills

One file in `drills/`: settings, question and explanation, divided by `---`.

```
# The title, which must not give away the idea
- kind: choose
- answers: decide / find out
- right: decide
- nothing wrong: yes
- after: 7 days from units/09_changelog
---
The question.
---
The explanation. It always says what would turn the answer around.
```

The kinds are `choose`, `sure` (the same, with 50 to 100 percent) and `open`
(write one line, then judge yourself). `nothing wrong` and `after` can be left
out. Of eight drills or more, a quarter have nothing wrong.

## Done means

- You went through it in a terminal, with an empty answer, with one word, and
  with the tool missing.
- `go run ./cmd/toolinglings verify 09` and `go test ./units/09_changelog/...`
  pass, and no test was skipped.
- The check refuses the files as shipped and the tempting answer, and accepts
  two that differ.
- What was not tried is named in `AUTHOR.md`: macOS, Windows, Docker, a track.
