// Command check plays the new colleague: it clones what is committed and types
// what README.md says. It does so today, tomorrow when there are newer packages,
// and with a Node that is too old.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/smithlings/toolinglings/internal/kit"
)

const (
	wanted = "Mill Pier: 06:10 12:05 18:40"
	oldAge = "v20.19.0"
)

func main() { kit.Main("06_works_here", check) }

func check(c *kit.C) {
	node := c.Need("node")
	ferry := filepath.Join(c.Dir, "ferry")
	status := c.Run(ferry, "git", "status", "--short")
	open := ""
	if text := strings.TrimSpace(status.Out); text != "" {
		open = "Not committed, so the new colleague does not have it:\n" + text
	}

	today, stop := registry(c, node, false)
	defer stop()
	tomorrow, stopToo := registry(c, node, true)
	defer stopToo()

	got := follow(c, ferry, today)
	if !c.Expect(got.ok && strings.Contains(got.text, wanted), "a new clone shows the ferries when somebody follows README.md", got.tail(), open) {
		return
	}
	got = follow(c, ferry, tomorrow)
	c.Expect(got.ok && strings.Contains(got.text, wanted), "it still does when newer packages have come out", got.tail(), "The registry now also has plain-times 1.2.9 and plain-pad 1.0.9.")

	// The file changes the number that npm and the program see. The rest of
	// this Node stays as it is.
	fake := filepath.Join(c.Temp(), "old.js")
	c.Fail(os.WriteFile(fake, []byte(`Object.defineProperty(process, "version", { value: "`+oldAge+`" });
Object.defineProperty(process, "versions", { value: { ...process.versions, node: "`+oldAge[1:]+`" } });
`), 0o644))
	got = follow(c, ferry, today, "NODE_OPTIONS=--require="+filepath.ToSlash(fake))
	c.Expect(!got.ok, "with Node "+oldAge[1:]+", which has no Object.groupBy, a command of README.md stops", "All of them went on. This is what they said:", got.tail())
}

type result struct {
	ok   bool   // all commands ended with 0
	text string // what they printed
}

// tail returns the last lines, without the ones that say where in Node an error
// passed by.
func (r result) tail() string {
	var lines []string
	for line := range strings.Lines(strings.TrimSpace(r.text)) {
		if word := strings.TrimSpace(line); word != "" && !strings.HasPrefix(word, "at ") {
			lines = append(lines, strings.TrimRight(line, "\n"))
		}
	}
	return strings.Join(lines[max(0, len(lines)-14):], "\n")
}

// follow clones the project and types the commands of its README.md, until one
// of them fails.
func follow(c *kit.C, ferry, address string, more ...string) result {
	dir := filepath.Join(c.Temp(), "ferry")
	clone := c.Run(c.Temp(), "git", "clone", "--quiet", "--no-hardlinks", ferry, dir)
	if clone.Code != 0 {
		c.Must(false, "the folder ferry can be cloned", clone.Out)
	}
	readme, err := os.ReadFile(filepath.Join(dir, "README.md"))
	if err != nil {
		c.Must(false, "there is a README.md in the clone")
	}
	env := append([]string{"npm_config_registry=" + address, "npm_config_cache=" + filepath.ToSlash(c.Temp())}, more...)
	all := result{ok: true}
	for _, line := range commands(string(readme)) {
		r := c.Run(dir, "env", append(env, "sh", "-c", line)...)
		all.text += fmt.Sprintf("$ %s\n%s\n", line, strings.TrimSpace(r.Out))
		if r.Code != 0 {
			all.text += fmt.Sprintf("exit code %d\n", r.Code)
			all.ok = false
			break
		}
	}
	if all.text == "" {
		return result{text: "There is no command in a block with three backticks in README.md."}
	}
	return all
}

// commands returns the lines in the blocks of a Markdown text, without the
// blocks that name another language, such as json. Lines that bring
// one to the folder or to the right Node are left out: the check is there
// already, and it cannot install another Node.
func commands(text string) []string {
	var all []string
	inside, shell := false, false
	for line := range strings.Lines(text) {
		line = strings.TrimPrefix(strings.TrimSpace(line), "$ ")
		first, _, _ := strings.Cut(line, " ")
		switch first {
		case "", "#", "cd", "nvm", "fnm", "mise", "volta":
			continue
		}
		kind, fence := strings.CutPrefix(line, "```")
		switch {
		case fence:
			inside = !inside
			shell = slices.Contains([]string{"", "sh", "bash", "shell", "console"}, kind)
		case inside && shell && !strings.HasPrefix(line, "git clone"):
			all = append(all, line)
		}
	}
	return all
}
