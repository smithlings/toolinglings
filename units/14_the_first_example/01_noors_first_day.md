# Noor's first day

A town has a small library of code that knows when the bins are collected.
The website uses it, and so does the screen in the town hall. Noor started this
morning. Her first task is a line for the screen, and she does what everybody
does. She opens the documentation, copies the first example, and runs it:

```
$ go run ./noor
there is no bin for "2027-06-07"
```

She reads her line again. It is the same as in the documentation, letter for
letter. She thinks that she has installed something wrong, and spends the
morning on that. At lunch she asks.

This is what she had read:

```
$ go doc Next
package pickup // import "bins.example/pickup"

func Next(kind, day string) (string, error)
    Next is the next day on which this kind of bin is collected, from day on.

        pickup.Next("2027-06-07", "paper") // 2027-06-10
```

In March somebody swapped the two arguments, for a good reason. The code was
changed everywhere, and all tests were green. The example is a comment.

Your copy is in `work/14_the_first_example`, in Go, TypeScript and Python. You
need only one of them. In the folder `typescript`, Noor's program starts with
`node src/noor.ts`, and in `python` with `python3 noor.py`.

Also taught in: Golings 22_library_design/05_example_docs, typescriptlings
25_library_design/05_doc_example. There you write one good example. Here the
example was good, and nobody noticed when it stopped being true.
