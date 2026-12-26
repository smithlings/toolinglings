# Your turn

Say she keeps it. Change `nightly.sh` so that its silence means something.
Leave `prices.sh` as it is, it belongs to somebody else. It is still started
with `sh nightly.sh FOLDER`. This has to hold:

- The pages are in the folder `site` now, and in folders below it.
- If all is good, the code is 0, and it says how many pages and how many prices
  it has looked at.
- If a page has the address for tests in it, or a price is wrong, the code is
  not 0, and it says something.
- If it could not look, the code is not 0, and it says something. It could not
  look if a file, a folder or `prices.sh` is missing, if a page cannot be read,
  or if `prices.sh` breaks off with any code that is not 0.
- If there was nothing to look at, no page or no price, that is not good
  either.

You do not have to repair the shop.

Then, in the folder of the course:

```
go run ./cmd/toolinglings check 05_no_news
```

It makes a good shop and eleven bad ones, and starts your script with each.
The next part shows answers.