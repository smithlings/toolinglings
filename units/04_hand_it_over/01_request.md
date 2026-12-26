# Can I have your script?

Yusuf has written a small script. Each night it looks into the folder with the
backups of his server, keeps the three newest, and removes the older ones. It
has run for two years, and nobody has had to think of it.

Today Dana from the next office writes to him:

> Your script that clears old backups is great, our disk is full all the time.
> Can I have it for our server? I would start it tonight, before I go on
> holiday.

Yusuf is proud, and wants to send it at once. He asks you to have a quick look
first: "It works, you can see that it works."

Your copy is in `work/04_hand_it_over`. Open a second terminal there. It has
Yusuf's `tidy.sh`, a bit of his server in `server/`, and a bit of Dana's in
`dana/`.

**Nothing in this unit deletes a file.** In the script you find the command
`gone` where Yusuf has `rm`. It is a file in the same folder. It prints what
`rm` would have deleted, writes it into `gone.txt`, and touches nothing. Leave
it like that, and do not put `rm` in its place, not even to see what happens.
You will soon know why.

(Yusuf and Dana are invented. Two accidents later in this unit are not. You
need `sh`: Linux and macOS have it, and on Windows it comes with Git. Plan an
hour, which is a guess.)
