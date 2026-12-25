# What could you do?

| Way | It costs | It holds |
| --- | --- | --- |
| Tell each new one what to do | an hour for each | until the next one |
| Write it into the README | ten minutes | what somebody reads and does |
| Commit the lockfile | a conflict now and then | all packages |
| Say which Node it needs | two lines | the version of Node |
| Put all in a container | one more tool for all | nearly everything |

**For Node there are two kinds of files, and they do different things.** One
kind helps a tool to fetch the right version, such as `.nvmrc` for nvm. It stops
nobody who does not use that tool. The other kind says what the project needs:
`engines` in `package.json`. npm only warns when it does not fit. There is a
setting that makes a stop of the warning, and the page about `package.json`
names it: [npm](https://docs.npmjs.com/cli/v11/configuring-npm/package-json).

**A container** holds the program together with its Node and its system. That
helps when a project needs a database or old system libraries. For this one
it would be a lot of machine for a small screen. (We could not try Docker here,
so there is no recipe.)

**Other languages, the same questions.** In Go, `go.mod` names the versions of
all packages and of Go itself, and `go.sum` their checksums. In Python, tools
such as uv write a lockfile. A file that only you have can happen to everybody.
