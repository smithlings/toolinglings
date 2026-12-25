# What happened

```
$ git log --format="%an, %as%n%n%B" --grep=Oduya
Yusuf, 2026-05-12

Repair what Ms Oduya wrote about

The concert page still pointed to the pictures, and they are down. If there
is no such page, it is plain text from now on.
```

The program now looks for a page before it makes a link. For `pictures.html`
there is none, and that is right. But for `form.html#trial` it looks for a page
with exactly that name. The part after the `#` is a place on the page `form`,
and not a page.

An AI wrote the answers here. Compare the reasons with yours.

**To Ines:** "It has been like that since 12 May. We repaired something on the
concert page, and that took your link with it. I bring it back today."

**The repair** has to leave out the part after `#` before it looks. If you
simply take back Yusuf's change, Ms Oduya writes again. The search gives you
the place, and also the reason why somebody changed it.

If all you wanted was the link back, you could have read `links.go` and been
done sooner. Then you would not know why the line is there.

## The four traps in this history

1. **Three commits in the middle do not build.** Yusuf forgot a file. With "it
   fails, so it is bad" the search ends at "Put a menu on each page". That is
   wrong: a commit that cannot be tested is not a bad one.
2. **The page stays there.** When the program fails, `public/` still holds the
   pages of the commit before, and `grep` reads those. So the script answers
   for another commit. It has to delete the old pages first.
3. **The page had another name.** Until 16 March it was `lessons.html`. A script
   that only knows `courses.html` calls all older commits bad.
4. **The words are new.** A script that looks for "Book your first lesson"
   finds the change that wrote these words.

You see 3 and 4 when you try the script on `march`. You see 1 and 2 only when
you ask: what does my script say when there is nothing to look at?

One script that works:

```
rm -rf public
go run . || exit 125
cat public/*.html | grep -q 'href="form.html#trial"'
```
