# Units

A unit takes 30 to 60 minutes. That is a guess. If you cannot decide, take the first one: it
needs no extra tool. There are also short questions for in between:
`go run ./cmd/toolinglings drill`.

| Unit | The problem | Needs, besides Go and git |
| --- | --- | --- |
| `01_six_minutes` | a program takes six minutes to start, and somebody wants a faster network | nothing |
| `02_two_chores` | two small wishes: write it yourself, or take a package? There is nothing to build | nothing |
| `03_your_promises` | a bank sends back the whole file if one line is wrong. You write the tool | a language that you know |
| `04_hand_it_over` | a two-year-old script has to move to another server tonight | `sh` |
| `05_no_news` | a check has found nothing since spring. Should it be switched off? | `sh` |
| `06_works_here` | the steps in the README fail for a new colleague | Node 22 |
| `07_format_and_lint` | a review has 31 remarks, and only one of them matters | setup, in Go or TypeScript (Node 22.18) |
| `08_hooks` | an untidy line was published although the hook said "tidied" | setup (lefthook) |
| `09_changelog` | a change broke eleven shops, and the release notes did not mention it | setup (git-cliff) |
| `10_leaked_key` | a key was public for a week, and the check for keys did not find it | setup (gitleaks or Betterleaks) |
| `11_green_tests` | the box office is broken, with all tests green and 94 percent coverage | Node 24, and some TypeScript |
| `12_which_change` | a link on a website disappeared some time since March | nothing |
| `13_openapi` | an app says "Invalid Date" since the server was updated | setup (oasdiff) |
| `14_the_first_example` | the first example in the documentation is wrong | Go, or TypeScript with Node 22.18 and setup (TypeDoc), or Python 3.10 |
| `15_always_green` | a test fails at home, but the server has been green for three weeks | Node 22, setup (actionlint) |
| `16_readable_change` | a reviewer cannot approve a change because it is too hard to read | nothing |
| `17_one_afternoon` | a list of complaints, and one afternoon to work on them | nothing |

## Also taught elsewhere

Twelve units repeat something from [Golings](https://github.com/smithlings/golings) or
[typescriptlings](https://github.com/smithlings/typescriptlings) with a new problem. If you have
done the other exercise, take the unit as a repetition or leave it out.

| Unit | Also taught in | What is different here |
| --- | --- | --- |
| `01_six_minutes` | Golings `26_tooling/03_slow_report`; typescriptlings `29_tooling/02_slow_export` | you first find out whether you need a profile |
| `06_works_here` | Golings `15_packages_modules/08_first_only_in_ci`, `10_recall_version_check`; typescriptlings `16_compiler_config/09_first_only_in_production` | you also make sure that it works on the next new computer |
| `07_format_and_lint` | Golings `26_tooling/09_review_lint_fixes`, `10_choose_settings`; typescriptlings `29_tooling/03_team_lint`, `12_review_lint_cleanup` | it starts from the people who review code |
| `08_hooks` | typescriptlings `29_tooling/07_long_files` | the check is right, but it looks at the wrong copy of the file |
| `09_changelog` | typescriptlings `29_tooling/08_choose_changelog`, `09_choose_commit_rules` | two working tools disagree |
| `10_leaked_key` | typescriptlings `24_architecture/13_puzzle_nothing_secret_in_the_log`, `16_compiler_config/04_env_file` | the secret is out already |
| `11_green_tests` | Golings `26_tooling/02_untested_branch`; typescriptlings `24_architecture/15_choose_booking_tests`, `29_tooling/06_untested_branch` | every line runs in a test, but the tests do not check the result |
| `12_which_change` | Golings `26_tooling/07_find_regression`; typescriptlings `29_tooling/01_wrong_total` | the history can fool your script in several ways |
| `13_openapi` | Golings `21_ecosystem/11_openapi_from_routes`, `27_beyond_rest/04_old_client`; typescriptlings `23_ecosystem/05_openapi_from_routes`, `31_beyond_rest/07_contract_changes` | the file exists, but no check compares it with the server |
| `14_the_first_example` | Golings `22_library_design/05_example_docs`; typescriptlings `25_library_design/05_doc_example` | the example was right once and went out of date |
| `15_always_green` | Golings `15_packages_modules/08_first_only_in_ci`; typescriptlings `29_tooling/13_first_slow_pipeline` | the server is green when it should be red |
| `16_readable_change` | Golings `26_tooling/13_split_the_change`, `14_keep_both_sides`; typescriptlings `29_tooling/14_split_the_change`, `15_keep_both_sides` | one line belongs to both changes |
