// Command build makes the folder ferry, the way it looks on the computer of
// somebody who has worked on it for months: with packages from last spring and
// with a file that Git does not know.
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/smithlings/toolinglings/internal/kit"
)

const (
	packageJSON = `{
  "name": "ferry",
  "version": "1.0.0",
  "private": true,
  "scripts": {
    "start": "node src/main.js",
    "test": "node --test"
  },
  "dependencies": {
    "plain-times": "^1.2.0"
  }
}
`
	npmrc = `# The packages come from the small registry next to this folder.
registry=http://127.0.0.1:4879/
omit-lockfile-registry-resolved=true
audit=false
fund=false
`
	board = `const { clock } = require("plain-times");

// board returns a line for each pier, with the times of its ferries.
function board(ferries) {
  const piers = Object.groupBy(ferries, (ferry) => ferry.pier);
  return Object.keys(piers).map((pier) => {
    const times = piers[pier].map((ferry) => clock(ferry.leaves));
    return ` + "`${pier}: ${times.join(\" \")}`" + `;
  });
}

module.exports = { board };
`
	mainJS = `const { board } = require("./board.js");
const ferries = require("../data/ferries.json");
const settings = require("../settings.json");

// Each pier has its own screen, and settings.json says which pier this is.
console.log(board(ferries.filter((ferry) => ferry.pier === settings.pier)).join("\n"));
`
	boardTest = `const test = require("node:test");
const assert = require("node:assert");
const { board } = require("../src/board.js");

test("a line for each pier", () => {
  const ferries = [
    { pier: "Mill Pier", leaves: 370 },
    { pier: "Island", leaves: 400 },
    { pier: "Mill Pier", leaves: 725 },
  ];
  assert.deepEqual(board(ferries), ["Mill Pier: 06:10 12:05", "Island: 06:40"]);
});
`
	ferries = `[
  { "pier": "Mill Pier", "leaves": 370 },
  { "pier": "Island", "leaves": 400 },
  { "pier": "Mill Pier", "leaves": 725 },
  { "pier": "Island", "leaves": 760 },
  { "pier": "Mill Pier", "leaves": 1120 }
]
`
	readme = "# Screens for the ferry\n\nThe screen at each pier shows when the ferries leave. How to begin:\n\n```\nnpm install\nnpm test\nnpm start\n```\n"

	padJS = `// pad writes a number with two digits.
exports.pad = (number) => String(number).padStart(2, "0");
`
	timesJS = `const { pad } = require("plain-pad");

// clock writes minutes after midnight as a time: 725 is 12:05.
exports.clock = (minutes) => ` + "`${pad(Math.floor(minutes / 60) % 24)}:${pad(minutes % 60)}`" + `;
`
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "please use: go run ./cmd/toolinglings start")
		os.Exit(kit.Broken)
	}
	dir := filepath.Join(os.Args[1], "ferry")
	if err := os.Mkdir(dir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(kit.Broken)
	}
	r := kit.NewRepo(dir)
	r.Write(".npmrc", npmrc)
	r.Write(".gitignore", "node_modules/\n")
	r.Write("package.json", packageJSON)
	r.Write("README.md", readme)
	r.Write("data/ferries.json", ferries)
	r.Write("src/board.js", board)
	r.Write("src/main.js", mainJS)
	r.Write("test/board.test.js", boardTest)
	r.Commit("Kai", "2026-04-13", "Screens for the ferry")
	r.Write(".gitignore", "node_modules/\nsettings.json\n")
	r.Commit("Kai", "2026-04-20", "Each pier has settings of its own")
	r.Write(".gitignore", "node_modules/\nsettings.json\npackage-lock.json\n")
	r.Commit("Kai", "2026-05-11", "Leave out package-lock.json\n\nIt only makes conflicts.\n")

	r.Write("settings.json", "{ \"pier\": \"Mill Pier\" }\n")
	module := func(name, about, code string) {
		r.Write("node_modules/"+name+"/package.json", about)
		r.Write("node_modules/"+name+"/index.js", code)
	}
	module("plain-pad", "{\n  \"name\": \"plain-pad\",\n  \"version\": \"1.0.0\",\n  \"main\": \"index.js\"\n}\n", padJS)
	module("plain-times", "{\n  \"name\": \"plain-times\",\n  \"version\": \"1.2.0\",\n  \"main\": \"index.js\",\n  \"dependencies\": { \"plain-pad\": \"^1.0.0\" }\n}\n", timesJS)
	if err := r.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(kit.Broken)
	}
}
