// This program checks the unit by making commits in a copy of the learner's
// repository and reading the release notes that come out.
package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/smithlings/toolinglings/internal/kit"
)

func main() { kit.Main("09_changelog", check) }

type message struct {
	text string
	mark string // words that nothing else in the notes has
	note string // for a breaking change, other words that would do as well
}

var (
	good = []message{
		{"feat: Print the best-before date", "best-before date", ""},
		{"fix(weight): Show grams under 100 g", "Show grams", ""},
	}
	routine = []message{
		{"chore: Update the font library", "font library", ""},
		{"ci: Keep the logs for a month", "logs for a month", ""},
	}
	breaking = []message{
		{"feat!: Want a name for every printer", "name for every printer", ""},
		{"fix(weight)!: Refuse a weight of zero", "weight of zero", ""},
		{"chore!: Need Windows 11", "Need Windows 11", ""},
		{"ci(build)!: Stop building for 32 bits", "for 32 bits", ""},
		{"chore: Tidy up the settings\n\nBREAKING CHANGE: The setting \"colour\" is now called \"ink\".", "Tidy up the settings", "is now called"},
		{"refactor: Load the printers once\n\nBREAKING CHANGE: A new printer needs a restart.", "Load the printers once", "needs a restart"},
	}
)

func check(c *kit.C) {
	c.Need("git-cliff")
	repo := c.Copy()
	accepts := func(m message) bool {
		c.Fail(os.WriteFile(filepath.Join(repo, "message.txt"), []byte(m.text+"\n"), 0o644))
		return c.Shell(repo, "./scripts/check-message message.txt").Code == 0
	}

	c.Expect(!accepts(message{text: "stuff"}), "a message without a type is still refused")
	for _, m := range slices.Concat(good, routine) {
		c.Must(accepts(m), "scripts/check-message still accepts \""+m.text+"\"")
	}
	c.Must(accepts(breaking[0]), "there is a way to commit a breaking change: \""+breaking[0].text+"\"")

	head := c.Run(repo, "git", "rev-parse", "HEAD")
	c.Must(head.Code == 0, "your folder is still a Git repository", head.Out)
	for _, m := range slices.Concat(good, routine, breaking) {
		if accepts(m) {
			made := c.Run(repo, "git", "commit", "--quiet", "--allow-empty", "--no-verify", "--message", m.text)
			if made.Code != 0 {
				c.Must(false, "Git makes commits in a copy of your repository", made.Out)
			}
		}
	}

	r := c.Run(repo, "git-cliff", "--config", "cliff.toml", strings.TrimSpace(head.Out)+"..HEAD")
	c.Must(r.Code == 0, "git-cliff writes the notes with your cliff.toml", r.Out)
	has := func(m message) bool {
		return strings.Contains(r.Out, m.mark) || m.note != "" && strings.Contains(r.Out, m.note)
	}
	for _, m := range good {
		c.Expect(has(m), "the notes have \""+m.text+"\"")
	}
	for _, m := range routine {
		c.Expect(!has(m), "the notes leave out \""+m.text+"\"")
	}
	for _, m := range breaking {
		first, more, _ := strings.Cut(m.text, "\n\n")
		seen := "The message was accepted, and the notes say nothing about it."
		if more != "" {
			seen += "\nIts last paragraph: " + more
		}
		c.Expect(!accepts(m) || has(m), "nobody can break something for the shops in silence: \""+first+"\"", seen)
	}
}
