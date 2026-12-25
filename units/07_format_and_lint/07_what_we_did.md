# What we did

An AI wrote this answer, and it is not the only one.

**What the old settings said.** In TypeScript 11 things, in Go 14. Most were
about numbers in the price list, empty lines and printing. Not one
of those has ever cost the club a boat. In Go, the line about the answer of
`save` was there all the time, in between. In TypeScript it was not there, and
nobody knew that.

**The rule that stays:** an answer that can be an error must not be thrown
away. In Go it is called `errcheck`, and golangci-lint has it on if you write
no settings at all. In TypeScript it is `noFloatingPromises`. If you have
ESLint already, you do not need Biome for this: typescript-eslint has a rule
for it too, `no-floating-promises`.

**The rule that goes:** no numbers in the code. It is not a bad rule for every
project. Here it does not help. A name such as `NINE_EUROS` tells nobody more
than `9` in a function that is called `price`.

**How to choose.** Turn a rule on, and read its first ten findings. If you
would change the code for most of them even without the rule, keep it. If you
start to write exceptions, let it go. A rule that people learn to scroll past
takes the good ones with it, like remark 19.

## Five answers that look right

- **`gofmt -l .` as the check.** It prints the name of the bad file and ends
  with 0. So the build is green.
- **Only `go vet`.** It is quiet about this mistake.
- **Biome with its recommended rules and nothing else.** Quiet too.
- **The rule in Biome turned on with `"on"`.** It finds the mistake, prints it,
  and ends with 0, because this rule is only an "info" at first. It needs
  `"error"`.
- **A check with `-w` or `--write`.** It repairs the copy in the build and is
  green. Your commit still has the bad file.

The first four were green on a program that promised one boat to two people.
So try a new check on something bad before you trust it. That is what our
`check` did with yours.

Your first look:

{{first 02_gate_sort}}

Your rules:

{{first 06_gate_which_stays}}
