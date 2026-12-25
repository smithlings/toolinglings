// Command check does what the server would do with some changes, good and bad
// ones, and compares what the hook, the README and the server call lint.
package main

import (
	"embed"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/smithlings/toolinglings/internal/kit"
)

const (
	goodProgram = `function clock(minutes) {
  const hours = Math.floor(minutes / 60) % 24;
  return ` + "`${String(hours).padStart(2, \"0\")}:${String(minutes % 60).padStart(2, \"0\")}`" + `;
}

function nextBus(times, now) {
  const next = times.find((time) => time >= now);
  return next === undefined ? "no bus today" : clock(next);
}

module.exports = { nextBus };
`
	goodTest = `const test = require("node:test");
const assert = require("node:assert");
const { nextBus } = require("../src/next.js");

test("the board", () => {
  const times = [360, 725, 1450];
  assert.equal(nextBus(times, 400), "12:05");
  assert.equal(nextBus(times, 1430), "00:10");
});
`
	program = "src/next.js"
	mark    = "toolinglings was here"
)

//go:embed newer
var newer embed.FS

func main() { kit.Main("15_always_green", check) }

func check(c *kit.C) {
	c.Need("node")
	linter := c.Need("actionlint")
	good := filepath.Join(c.Temp(), "good")
	c.Fail(kit.CopyDir(good, c.Dir))
	c.Fail(os.RemoveAll(filepath.Join(good, "node_modules")))
	// Tests of the learner may fit only to the program of the learner.
	c.Fail(filepath.WalkDir(good, func(path string, _ os.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(path, ".test.js") {
			err = os.Remove(path)
		}
		return err
	}))
	write(c, good, program, goodProgram)
	write(c, good, "test/next.test.js", goodTest)

	all := workflows(c, good, linter)
	var asked []workflow
	why := ""
	for _, w := range all {
		ok, reason := w.onPullRequest()
		if ok {
			asked = append(asked, w)
		} else {
			why += w.name + ": " + reason + "\n"
		}
	}
	if !c.Expect(len(asked) > 0, "the server looks at each pull request, before it is in main", why) {
		asked = all // the rest is worth knowing, too
	}
	server := func(tree string) (bool, string) {
		green, log := true, ""
		for _, w := range asked {
			g, l := serve(c, w, tree)
			green, log = green && g, log+l
		}
		return green, log
	}
	red := func(what string, change func(dir string)) {
		dir := filepath.Join(c.Temp(), "tree")
		c.Fail(kit.CopyDir(dir, good))
		change(dir)
		green, log := server(dir)
		c.Expect(!green, "the server is red "+what, "It is green. The steps:", log)
	}

	green, log := server(good)
	c.Expect(green, "the server is green for a change in which all is well", "It is red. The steps:", log)
	red("when a test fails", func(dir string) {
		write(c, dir, program, strings.Replace(goodProgram, " % 24", "", 1))
	})
	red("when lint finds something in src", func(dir string) {
		write(c, dir, program, "var seats = 40;\n"+goodProgram)
	})
	red("when package.json and package-lock.json do not agree", func(dir string) {
		const file = "vendor/plain-lint-1.3.0.tgz"
		data, err := newer.ReadFile("newer/" + filepath.Base(file))
		c.Fail(err)
		write(c, dir, file, string(data))
		write(c, dir, "package.json", strings.ReplaceAll(read(c, dir, "package.json"), "1.2.0", "1.3.0"))
	})

	// The word lint: the script gets another meaning, and each place has to
	// notice it.
	install := c.Run(good, "npm", "ci")
	need(c, install.Code == 0, "npm ci works in the folder", install.Out)
	hook := func(dir string) kit.Result { return c.Run(dir, "sh", "hooks/pre-commit") }
	r := hook(good)
	c.Expect(r.Code == 0, "the hook lets a good change through", r.Out)

	other := filepath.Join(c.Temp(), "other")
	c.Fail(kit.CopyDir(other, good))
	redefine(c, other, "lint")
	r = hook(other)
	c.Expect(r.Code != 0 && strings.Contains(r.Out, mark), "the hook calls the lint of package.json, and stops when that fails", said(r.Out))
	text := ""
	for _, line := range commands(read(c, other, "README.md")) {
		text += c.Shell(other, line).Out
	}
	c.Expect(strings.Contains(text, mark), "the commands in README.md call it, too", said(text))
	_, log = server(other)
	c.Expect(strings.Contains(log, mark), "the server calls it, too", said(log))
}

func said(text string) string {
	if strings.TrimSpace(text) == "" {
		return "With another lint in package.json, it said nothing."
	}
	return "With another lint in package.json, it still said:\n" + ends(text)
}

// redefine lets a script of package.json fail with a line of our own.
func redefine(c *kit.C, dir, name string) {
	var all map[string]any
	err := json.Unmarshal([]byte(read(c, dir, "package.json")), &all)
	scripts, _ := all["scripts"].(map[string]any)
	need(c, err == nil && scripts[name] != nil, "package.json has a script "+name)
	scripts[name] = "node other.js"
	text, err := json.MarshalIndent(all, "", "  ")
	c.Fail(err)
	write(c, dir, "package.json", string(text))
	write(c, dir, "other.js", "console.log(\""+mark+"\");\nprocess.exit(1);\n")
}

// commands returns the lines in the blocks of a Markdown text, without the
// blocks that name another language, such as json.
func commands(text string) []string {
	var all []string
	inside, shell := false, false
	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		if kind, ok := strings.CutPrefix(line, "```"); ok {
			inside = !inside
			shell = slices.Contains([]string{"", "sh", "bash", "shell", "console"}, kind)
		} else if inside && shell && line != "" {
			all = append(all, strings.TrimPrefix(line, "$ "))
		}
	}
	return all
}

func read(c *kit.C, dir, name string) string {
	text, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
	need(c, err == nil, "there is a file "+name)
	return string(text)
}

func write(c *kit.C, dir, name, text string) {
	file := filepath.Join(dir, filepath.FromSlash(name))
	c.Fail(os.MkdirAll(filepath.Dir(file), 0o755))
	c.Fail(os.WriteFile(file, []byte(text), 0o644))
}
