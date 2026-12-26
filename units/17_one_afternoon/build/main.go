// Command build puts the files of Harbour Radio into a history. It gives some
// things away that the learner is supposed to find.
package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/smithlings/toolinglings/internal/kit"
)

const (
	// An invented key, in two parts, so that no scanner stops at this file.
	key = "dummy-4Rk8Tz2W" + "q7Lm9Xc3Vb6Np1"

	readme = `# Harbour Radio

The website of a small radio station: what is on now, what comes next, and old
shows to listen to. Made by volunteers. Everybody can read this repository.

- docs/setup.md: how to begin
- docs/stream.md: how the sound gets to the listeners
- notes/: things that were collected for you
`
	stream = `# The stream

The studio sends the sound to stream.harbour.example. The program needs a key
for that, STREAM_KEY. Whoever has it can send in place of the studio.

It is the same one since the station began. Only Marit can make a new one, on
the website of the provider. It takes two minutes, and then the studio needs
it, too.
`
	config = `module.exports = {
  stream: "stream.harbour.example",
  streamKey: "` + key + `",
};
`
	schedule = `// showAt returns what is on. A day begins at midnight, and Sunday is 0.
const shows = {
  0: [[8, "Church and Coffee"], [18, "Jazz with Ove"], [21, "Night Harbour"]],
  1: [[6, "Early Boats"], [12, "Lunch"], [20, "Quiet Water"]],
};

function showAt(day, hour) {
  const today = shows[day].filter(([from]) => from <= hour);
  return today.length > 0 ? today.at(-1)[1] : "Music";
}

module.exports = { showAt };
`
	workflow = `name: check
on:
  push:
    branches: [main]
jobs:
  check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-node@v7
        with:
          node-version: 22
      - run: npm ci
      - run: npm test
      - run: npm run archive
      - run: npm run online
`
)

func main() { kit.Build(build) }

func build(r *kit.Repo) {
	// The files of practice/ belong to the last commits.
	hold := filepath.Join(filepath.Dir(r.Dir), "hold")
	must(os.Mkdir(hold, 0o755))
	for _, name := range []string{"notes", "PLAN.md", "docs"} {
		must(os.Rename(filepath.Join(r.Dir, name), filepath.Join(hold, name)))
	}
	r.Write("README.md", strings.Replace(readme, "- notes/: things that were collected for you\n", "", 1))
	r.Write("docs/stream.md", stream)
	r.Write("src/config.js", config)
	r.Write("src/schedule.js", schedule)
	r.Commit("Emil", "2024-09-02", "The website of Harbour Radio")
	r.Write(".github/workflows/check.yml", workflow)
	r.Commit("Emil", "2025-02-10", "Test, and put it online")
	r.Write("src/config.js", strings.Replace(config, `"`+key+`"`, "process.env.STREAM_KEY", 1))
	r.Commit("Emil", "2026-06-08", "Take the key out of config.js")
	r.Write(".github/workflows/check.yml", strings.Replace(workflow, "      - run: npm test\n", "      - run: npm test\n        continue-on-error: true\n", 1))
	r.Commit("Emil", "2026-09-28", "The new colours have to go online today\n\nA test is red. I look at it tomorrow.\n")
	night := strings.Replace(schedule, `[21, "Night Harbour"]`, `[22, "Night Harbour"]`, 1)
	r.Write("src/schedule.js", night)
	r.Commit("Tilda", "2026-10-26", "Shows for the winter")
	r.Write("src/schedule.js", schedule)
	r.Commit("Emil", "2026-11-02", "Put the right show on Sunday evening")
	r.Write("src/schedule.js", strings.Replace(night, "// showAt returns what is on.", "// showAt returns what is on, also when a show lasts three hours.", 1))
	r.Commit("Emil", "2026-12-04", "Shows that last three hours")
	must(os.RemoveAll(filepath.Join(r.Dir, "notes")))
	must(os.Rename(filepath.Join(hold, "docs", "setup.md"), filepath.Join(r.Dir, "docs", "setup.md")))
	must(os.Rename(filepath.Join(hold, "notes"), filepath.Join(r.Dir, "notes")))
	must(os.Rename(filepath.Join(hold, "PLAN.md"), filepath.Join(r.Dir, "PLAN.md")))
	must(os.RemoveAll(hold))
	r.Write("README.md", readme)
	r.Commit("Marit", "2026-12-14", "Notes for the afternoon")
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
