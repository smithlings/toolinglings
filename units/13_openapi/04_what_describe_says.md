# What the server says about itself

First the five changes. Harmless are 1 and 3. An app does not look at a field
that it does not know, if it is written with some care. And what it sends
today is still allowed. The others take something away, or ask for something
new.

Compare what the server is now with the file:

```
$ go run . describe | diff openapi.json - | grep back
<           "back": {
>           "back_on": {
<           "back"
>           "back_on"
```

It is tempting to write the new file over the old one. Then there is no
difference any more, but Karim's app is as broken as before, and nothing says
so.

For the second question there is a program that knows what is harmless in such
a file. It is called oasdiff. This fetches it into the folder `.tools`, and
asks first:

```
go run ./cmd/toolinglings setup 13_openapi
```

At its end it prints a line with `export PATH`. Type that once, and your
terminal finds the program. Then `oasdiff breaking OLD NEW` compares two files.
Look at `oasdiff breaking --help` before you use it in a build. A build does not
read what a program prints. It looks only at the number with which the program
ends, and `echo $?` shows you that number.
