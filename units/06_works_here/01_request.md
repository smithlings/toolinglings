# "It works on my machine"

You have looked after the screens at a ferry for two years. On Monday, Sam
starts, and the first task is to get the program to run. At noon Sam writes:

> I did what the README says, and I get this:
> `TypeError: Object.groupBy is not a function`. Then I installed a newer Node,
> and now a test is red. I have not changed anything yet! Does it work for you?

Of course it does. You need Node for this unit. Your folder is
`work/06_works_here`, and there are two things in it: `ferry` is the project as
it lies on your computer, and `registry` is a small shop for npm packages, so
that nothing here needs the network. Open a terminal in `work/06_works_here`,
start the shop, and leave it open for the whole unit:

```
node registry/server.js
```

Open a second terminal in the same folder, and see that you are right:

```
$ cd ferry && npm start --silent
Mill Pier: 06:10 12:05 18:40
```

Now play Sam. A clone is what somebody else gets from you. It has everything
that is in Git, and nothing else:

```
$ git clone --quiet ferry sam
$ cd sam && npm install --silent
$ cd sam && npm test 2>&1 | grep -E "^ +(actual|expected)"
    actual: [ 'Mill Pier: 06.10 12.05', 'Island: 06.40' ],
    expected: [ 'Mill Pier: 06:10 12:05', 'Island: 06:40' ],
```

Sam is right, too. And if you repaired the test, there would be a next surprise.
Do you want to see it? Type `npm start` in the folder `sam`.

(The ferry, Sam and the packages are invented. The messages are real. Delete
the folder `sam` whenever you like, and clone it again.)

Also taught in: Golings `15_packages_modules/08_first_only_in_ci` and
`15_packages_modules/10_recall_version_check`, typescriptlings
`16_compiler_config/09_first_only_in_production`. There you find the cause by
reading. Here you have to make sure that a new computer is no surprise.
