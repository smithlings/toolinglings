# What we did

An AI wrote this answer, and it is not the only one.

In `types.go` the name is `back` again, because that is what Karim was
promised. The two commands:

```
drift: go run . describe | diff - openapi.json
breaking: oasdiff breaking --fail-on ERR released.json openapi.json
```

If you want the new name: send both for a while, `back` and `back_on`. That
only adds a field. Mark the old one in the file as `deprecated`, tell Karim,
and look in the logs of the server or ask him before you take it away. This is
slower, but Karim's app works all the time.

## Five answers that look right

- **The build writes the file:** `go run . describe > openapi.json`. There can
  never be a difference, so this step is always green. Use it at your desk,
  but not as a check.
- **`oasdiff breaking` without `--fail-on`.** It prints the error and
  ends with 0. The build goes on.
- **`oasdiff breaking` for the drift.** It is silent about a new field that only
  the server has. That is harmless for Karim, and the file is still wrong.
- **Any difference is refused:** `cmp released.json openapi.json`. That stops
  `back_on`, and every harmless change too. After the third false alarm
  somebody turns it off.
- **A new `released.json`, so that it fits again.** The check then says that
  Karim has a file that he has never seen.

Your first look:

{{first 02_gate_who_is_right}}

Next time:

{{first 06_gate_next_time}}
