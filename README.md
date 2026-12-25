# toolinglings

Small units about the tools around the code: hooks, linters, release notes,
checks on a server, a history that somebody else has to read.

Nearly all begin with something that went wrong, and no tool is named at
first. You see it happen, say what you would want to know or to stop, look at
the ways there are, and repair it. Doing without a tool is among them, and
sometimes it is the best one.

You will not know these tools well afterwards. You will have used each of them
once, on something small, and tried what it does not notice. The last part of
most units with a tool says how to begin with it in a project of your own.

This repo is young and will probably need more work. If you like it, look in
again once in a while: units may have been added, repaired or taken out.

## What is there

Seventeen units. Five are new here, and twelve repeat something from
[Golings](https://github.com/smithlings/golings) or
[typescriptlings](https://github.com/smithlings/typescriptlings). There are also 13
drills, short questions for in between: `go run ./cmd/toolinglings drill`.

| Unit | It begins with | Needs, besides Go and git |
| --- | --- | --- |
| `01_six_minutes` | a program takes six minutes to start, and somebody wants a faster network | nothing |
| `02_two_chores` | two small wishes: write it, or take a package? A decision, with nothing to build | nothing |
| `03_your_promises` | a bank sends back the whole file if one line is wrong. You write the tool | a language that you know |
| `04_hand_it_over` | a script that has run well for two years goes to another server tonight | `sh` |
| `05_no_news` | a check has found nothing since spring, so may it be switched off? | `sh` |
| `06_works_here` | a new colleague does what the README says, and it does not work | Node 22 |
| `07_format_and_lint` | 31 remarks on a change, and the one that matters is among them | setup, in Go or TypeScript (Node 22.18) |
| `08_hooks` | the hook said "tidied", and the untidy line was published | setup (lefthook) |
| `09_changelog` | something breaks for eleven shops, and the release notes had no word about it | setup (git-cliff) |
| `10_leaked_key` | a key was public for a week, and the check for keys was green | setup (gitleaks or Betterleaks) |
| `11_green_tests` | all tests are green, coverage is 94 percent, and there is a queue at the box office | Node 24, and some TypeScript |
| `12_which_change` | a link on a website is gone, some time since March | nothing |
| `13_openapi` | an app says "Invalid Date" since the server was updated | setup (oasdiff) |
| `14_the_first_example` | somebody copies the first example of the documentation, and it is wrong | Go, or TypeScript with Node 22.18 and setup (TypeDoc), or Python 3.10 |
| `15_always_green` | a test is red at home, and the server is green for three weeks | Node 22, setup (actionlint) |
| `16_readable_change` | "I have looked at it twice, and I cannot say yes to it" | nothing |
| `17_one_afternoon` | a list of complaints, and one afternoon to do something about them | nothing |

The units do not build on each other, so begin with whatever annoys you at the
moment. If you cannot decide, take the first one: it needs no tool.

Plan 30 to 60 minutes for one. We have guessed that and not measured it.

## Start

You need [git](https://git-scm.com/install) 2.28 or later,
[Go](https://go.dev/doc/install) 1.27 or later, and a text editor. You do not
have to know Go, except where the table says so. These commands show whether
both are there. Units that also need [Node](https://nodejs.org) or Python say so
in the table:

```
git --version
go version
```

Then:

```
git clone https://github.com/smithlings/toolinglings
cd toolinglings
go run ./cmd/toolinglings list
go run ./cmd/toolinglings start 01
```

The first command takes longer, because Go builds the runner. It was half a
minute here. A part of a name is enough, here the number. `start` shows the
unit one part at a time and waits for Enter.

- When it asks you something, it names a file in `journal/`. Write your answer
  there, save, and press Enter. A few words are enough, and `skip` goes on
  without.
- The files you work on are in `work/`, in a folder with the name of the unit.
  They are yours, and nothing overwrites them. To begin a unit again, give
  that folder another name.
- Stop with `stop` or Ctrl+C. The same command goes on from there.

When you have changed something, let the check look at it:

```
go run ./cmd/toolinglings check 09
```

It tries out what your files do, in a copy. It does not compare them with
ours, so your solution may look quite different. The answers of the unit come
after it: `start` goes on there when the check was content once, or when you
type `skip`.

## The tools

Some units need a tool that you may not have. This says which one, what it is
for, how large it is and under which licence, and then it asks you:

```
go run ./cmd/toolinglings setup 09
```

- After a "yes" it fetches one fixed version, compares its checksum, and puts
  it into the folder `.tools` of this course. It does not need `sudo`, and it
  installs nothing outside of that folder. (npm also keeps a copy of what it
  has fetched in its own cache.)
- If you have the tool already and its version fits, yours is used.
- `setup 09 --remove` deletes it again.
- Without the tool you can still read the unit. `check` then says "not run".

Only `setup` uses the network, and Go or npm if they have to fetch themselves.

### With Docker

If you would rather not install Go, this should work, in the folder of the
course. **We have not tried it**, because there is no Docker where this was
written:

```
docker run --rm -it -v "$PWD":/course -w /course golang:1.27 bash
```

Then type the commands from above. It has no Node, so units that need Node do
not work there, and it may leave files that belong to `root`.

## Also taught elsewhere

These have a new problem and a new setting, and everything you need is
explained again. If you have done the other exercise, take the unit as a
repetition or leave it out. We repeat them on purpose: the tools are not tied
to one language, and doing something a second time in another place is
practice. Whether it helps you in a third place, we do not know.

| Unit | Also taught in | What is different here |
| --- | --- | --- |
| `01_six_minutes` | Golings `26_tooling/03_slow_report`; typescriptlings `29_tooling/02_slow_export` | you first find out whether a profile is the right thing at all |
| `06_works_here` | Golings `15_packages_modules/08_first_only_in_ci`, `10_recall_version_check`; typescriptlings `16_compiler_config/09_first_only_in_production` | you do not only find the cause, you make sure that the next new computer is no surprise |
| `07_format_and_lint` | Golings `26_tooling/09_review_lint_fixes`, `10_choose_settings`; typescriptlings `29_tooling/03_team_lint`, `12_review_lint_cleanup` | it starts from people who read code, not from a tool and its findings |
| `08_hooks` | typescriptlings `29_tooling/07_long_files` | the check is right, and it looks at the wrong copy of the file |
| `09_changelog` | typescriptlings `29_tooling/08_choose_changelog`, `09_choose_commit_rules` | both tools exist and work, and they do not agree |
| `10_leaked_key` | typescriptlings `24_architecture/13_puzzle_nothing_secret_in_the_log`, `16_compiler_config/04_env_file` | the secret is out already |
| `11_green_tests` | Golings `26_tooling/02_untested_branch`; typescriptlings `24_architecture/15_choose_booking_tests`, `29_tooling/06_untested_branch` | every line runs in a test, and nobody finds out anything |
| `12_which_change` | Golings `26_tooling/07_find_regression`; typescriptlings `29_tooling/01_wrong_total` | the history has more than one way to fool your script |
| `13_openapi` | Golings `21_ecosystem/11_openapi_from_routes`, `27_beyond_rest/04_old_client`; typescriptlings `23_ecosystem/05_openapi_from_routes`, `31_beyond_rest/07_contract_changes` | the file is there, and nobody watches it |
| `14_the_first_example` | Golings `22_library_design/05_example_docs`; typescriptlings `25_library_design/05_doc_example` | the example was good, and nobody noticed when it stopped being true |
| `15_always_green` | Golings `15_packages_modules/08_first_only_in_ci`; typescriptlings `29_tooling/13_first_slow_pipeline` | the server is green, which is harder to notice than red |
| `16_readable_change` | Golings `26_tooling/13_split_the_change`, `14_keep_both_sides`; typescriptlings `29_tooling/14_split_the_change`, `15_keep_both_sides` | one line belongs to both changes |

## What it cannot do

- A check knows some good answers and some tempting wrong ones. If it refuses
  something that you think is right, you may be right.
- A check cannot see whether a tool was a good idea. That is what the texts
  and your own answers are for.
- An AI wrote all of it, also the answers that you compare yours with. No
  experienced developer has checked them yet. Facts have a link next to them
  or in [CREDITS.md](CREDITS.md).
- Tools change. What a unit says was true for the version that `setup`
  fetches.

## Known quirks

- No learner has gone through it yet. If you get stuck, the fault may be ours.
- It has only been run on Linux. On Windows, use Git Bash, which comes with
  git. macOS, Windows, the checks on GitHub and Docker are untested.
- Parts that you have not reached are ordinary files in `units/`. `AUTHOR.md`
  and `check/` in the folder of a unit give everything away.

## More

- `go run ./cmd/toolinglings help` lists all commands.
- [Writing a unit](guides/writing-units.md)
- [Sources](CREDITS.md)

## Licence

MIT. See [LICENSE](LICENSE). The tools have their own licences, and `setup`
names them.
