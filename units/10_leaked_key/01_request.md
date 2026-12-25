# The key is gone, is it not?

A sailing school has a board in the boat house that shows the wind. The
numbers come from a weather service called Gale, which wants money for them,
and a key from whoever asks. On Sunday evening Femke writes to you:

> A small accident. Since Monday our key for Gale was in `settings.env`, in
> the repository, and that one is public. I have just taken the file out and
> pushed, so that is done. The key is in `settings.local` now, which Git
> ignores. The board works. Only one thing: Joris had set up a check on the
> server that looks for keys, and it is green, also with the key in there. Can
> you have a look at that when you have time? No hurry.

Is there no hurry?

You have a copy in `work/10_leaked_key`, with two folders. `repo` is the
repository of the school. `service` stands for the website of Gale:
`service/gale` shows what you could do there. Open a second terminal in the
folder of the course:

```
go run ./cmd/toolinglings setup 10_leaked_key
cd work/10_leaked_key
service/gale
```

`setup` offers two tools that look for keys, and says what they are. Take the
first one if you are not sure. It ends with a line that begins with `export`,
and you type that one, too.

(The school, the people and Gale are invented. All keys here begin with
`dummy-` and open nothing anywhere.)

Also taught in: typescriptlings
24_architecture/13_puzzle_nothing_secret_in_the_log and
16_compiler_config/04_env_file. There you keep a secret from getting out.
Here it is out.
