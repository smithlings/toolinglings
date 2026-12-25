# All good

This is how the script looks at the shop tonight:

```
$ sh nightly.sh shop
wrong price: poster 12.5
4 prices, 1 wrong
nightly: all good
```

This is the code it ends with. The server sends a mail only if it is not 0:

```
$ sh nightly.sh shop > /dev/null; echo $?
0
```

So it finds a wrong price and tells nobody. There is also something that it
does not find at all. No page may show the address for tests:

```
$ grep -r 'test@shop.example' shop
shop/site/contact.html:<p>Write to test@shop.example</p>
```

Mails to the museum have reached nobody.

Read `nightly.sh` now, and `prices.sh`, which it calls. Find out for both
mistakes why nobody has heard of them. Do not repair anything yet.
