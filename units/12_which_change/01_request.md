# The link that went away

You look after the website of a small music school. On Monday, Ines from the
office writes to you:

> Nobody has booked a first lesson since the spring. I looked at the page
> Courses, and "Book your first lesson" is there, but one cannot click on it.
> In March it was a link to our form, I am sure of that. What has happened?

Your copy of the website is in `work/12_which_change`. Open a second terminal,
go to that folder and stay there for the whole unit.

The school has a small program of its own. It reads the texts in `content/` and
makes the pages in `public/`. It is written in Go, and you do not have to
understand it. Start it, and look at the end of the page:

```
$ go run .
5 pages in public/
$ grep Book public/courses.html
<p>Book your first lesson</p>
```

The text for this page does ask for a link. Behind the same words stands the
address of the form:

```
$ grep -o "form.*trial" content/courses.txt
form.html#trial
```

So Ines is right: the text asks for a link, and the page has none. She is also
right about March. The website that went online then has the tag `march`, a name
for one commit:

```
$ git checkout --quiet march
$ go run .
5 pages in public/
$ grep form public/lessons.html
<p><a href="form.html#trial">Sign up for a trial lesson</a></p>
$ git checkout --quiet main
```

How many changes came after that?

```
$ git rev-list --count march..main
29
```

(A commit is one saved change. The school, the people and the history are
invented. The commands are the real ones.)

Also taught in: Golings `26_tooling/07_find_regression`, typescriptlings
`29_tooling/01_wrong_total`. There you look for a cent on an invoice. If you
have done one of them, you know the commands. What is different here is the
script: this history has more than one way to fool it.
