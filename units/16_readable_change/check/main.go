// Command check looks at two branches of the learner: split, with one change in
// each commit, and both, with the colleague's change on top. It starts the
// program in each commit and compares the prices.
package main

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/smithlings/toolinglings/internal/kit"
)

const wanted = `age      wednesday  other days
 0 -  3       free        free
 4 - 15       2.00        3.00
16 - 99       5.50        5.50
`

func main() { kit.Main("16_readable_change", check) }

func check(c *kit.C) {
	dir := filepath.Join(c.Temp(), "tickets")
	git(c, c.Dir, "clone", "--quiet", "--no-hardlinks", ".", dir)
	branch := func(name string) string {
		r := c.Run(dir, "git", "rev-parse", "--quiet", "--verify", "origin/"+name+"^{commit}")
		c.Must(r.Code == 0, "there is a branch "+name)
		return strings.TrimSpace(r.Out)
	}

	split := branch("split")
	c.Must(c.Run(dir, "git", "merge-base", "--is-ancestor", "origin/main", split).Code == 0, "split begins at main")
	c.Expect(c.Run(dir, "git", "diff", "--quiet", "origin/cleanup", split).Code == 0,
		"at the end of split, the files are the same as at the end of cleanup",
		c.Run(dir, "git", "diff", "--stat", "origin/cleanup", split).Out)

	var changes, story []string
	mixed := false
	was, words := prices(c, dir, "origin/main"), kids(c, dir, "origin/main")
	for _, line := range strings.Split(strings.TrimSpace(git(c, dir, "log", "--reverse", "--format=%H %s", "origin/main.."+split)), "\n") {
		rev, subject, _ := strings.Cut(line, " ")
		is, now := prices(c, dir, rev), kids(c, dir, rev)
		text := "same prices"
		if is != was {
			text = "other prices"
			changes = append(changes, subject)
			mixed = mixed || now != words
		}
		if now != words {
			text += ", new words"
		}
		story = append(story, fmt.Sprintf("%-24s %s", text, subject))
		was, words = is, now
	}
	seen := strings.Join(story, "\n")
	c.Expect(len(changes) == 1, "exactly one commit of split changes what somebody pays", seen, "This is how the last one looks:", was)
	c.Expect(len(changes) > 0 && !mixed, "the commit that changes the prices gives nothing a new name", seen)

	both := branch("both")
	open := ""
	if text := strings.TrimSpace(c.Run(c.Dir, "git", "status", "--short").Out); text != "" {
		open = "In the folder, this is in no commit yet:\n" + text
	}
	marks := c.Run(dir, "git", "grep", "-nE", "^(<<<<<<<|=======|>>>>>>>)", both)
	c.Expect(marks.Code == 1, "no marks of a conflict are left in both", marks.Out)
	got := prices(c, dir, both)
	c.Expect(got == wanted, "in both, children up to 15 pay 2.00 on Wednesday and 3.00 on other days", "go run . table prints:", got, open)
	missing := ""
	if !strings.Contains(git(c, dir, "grep", "-hi", "wednesday", both, "--", "docs"), "2.00") {
		missing = "docs/ no longer says what a Wednesday costs"
	}
	c.Expect(missing == "", "in both, the paper at the desk knows the Wednesday, too", missing)
	left := c.Run(dir, "git", "grep", "-niw", "-E", word, both)
	c.Expect(left.Code == 1, "in both, nothing is called kid any more", strings.ReplaceAll(left.Out, both+":", ""))
}

// prices returns what the program prints in a commit, or its complaint.
func prices(c *kit.C, dir, rev string) string {
	git(c, dir, "checkout", "--quiet", "--force", "--detach", rev)
	return c.Run(dir, "go", "run", ".", "table").Out
}

const word = "[a-z_]*kids?[a-z_]*"

var kid = regexp.MustCompile("(?i)kid")

// kids counts how often the old word is in the names and texts of a commit.
func kids(c *kit.C, dir, rev string) int {
	names := git(c, dir, "ls-tree", "-r", "--name-only", rev)
	texts := c.Run(dir, "git", "grep", "-hi", "kid", rev).Out
	return len(kid.FindAllString(names+texts, -1))
}

func git(c *kit.C, dir string, args ...string) string {
	r := c.Run(dir, "git", args...)
	if r.Code != 0 && !(args[0] == "grep" && r.Code == 1) {
		c.Fail(fmt.Errorf("git %s: %s", args[0], r.Out))
	}
	return r.Out
}
