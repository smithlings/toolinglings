// Command check tries the learner's script on commits whose state is known, and
// then lets git bisect use it. The answer is in this file.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/smithlings/toolinglings/internal/kit"
)

const (
	culprit = "Repair what Ms Oduya wrote about"
	noBuild = "The concert starts at 18:30"
	script  = "look.sh"
	answer  = "ANSWER"
)

func main() { kit.Main("12_which_change", check) }

func check(c *kit.C) {
	text, err := os.ReadFile(filepath.Join(c.Dir, script))
	c.Must(err == nil, "there is a script look.sh in the folder")

	dir := filepath.Join(c.Temp(), "site")
	git(c, c.Dir, "clone", "--quiet", "--no-hardlinks", ".", dir)
	c.Fail(os.WriteFile(filepath.Join(dir, script), text, 0o755))
	first, last, broken := "march", find(c, dir, "Open again after the summer"), find(c, dir, noBuild)

	fmt.Fprintln(c.Out, "\nIn a clean copy of your repository, without your folder public/:")
	both := true
	old := ""
	if _, err := os.Stat(filepath.Join(c.Dir, "public")); err == nil {
		old = "Your own folder has a public/ from before. With it, the script can say something else."
	}
	try := func(rev, what string, fits func(int) bool) {
		git(c, dir, "checkout", "--quiet", "--force", "--detach", rev)
		got := look(c, dir)
		both = c.Expect(fits(got.Code), what, fmt.Sprintf("exit code %d. It printed:", got.Code), lines(got.Out), old) && both
	}
	good := func(code int) bool { return code == 0 }
	bad := func(code int) bool { return code > 0 && code < 128 && code != 125 }
	skip := func(code int) bool { return code == 125 }
	try(first, "on the tag march, where the link is there, look.sh ends with 0", good)
	try(broken, "after that, on a commit that does not build, it ends with 125", skip)
	try(last, "on the newest commit, where the link is gone, it ends with 1", bad)
	try(broken, "after that, on the commit that does not build, it ends with 125", skip)

	if both {
		git(c, dir, "checkout", "--quiet", "--force", "--detach", last)
		git(c, dir, "bisect", "start", last, first)
		run := c.Run(dir, "git", "bisect", "run", "sh", script)
		found := subject(c, dir, "refs/bisect/bad")
		c.Expect(run.Code == 0 && found == culprit, "git bisect run comes to the end with it, and finds the change", "it ended at: "+found, lines(run.Out))
	}

	said, err := os.ReadFile(filepath.Join(c.Dir, answer))
	c.Must(err == nil && strings.TrimSpace(string(said)) != "", "there is a file ANSWER with the commit in it")
	named := strings.TrimSpace(string(said))
	rev := named
	if !hash(named) {
		rev = find(c, dir, strings.Trim(named, `"`))
	}
	if rev == "" || c.Run(dir, "git", "cat-file", "-e", rev+"^{commit}").Code != 0 {
		c.Expect(false, "ANSWER names a commit after march", "there is no such commit: "+named, "Write the first line of its message, or its number.")
		return
	}
	named = subject(c, dir, rev)
	c.Expect(named == culprit, "ANSWER names the first commit without the link", "ANSWER: "+named, before(c, dir, rev))
}

// before says what is true at rev and at the commit before it.
func before(c *kit.C, dir, rev string) string {
	state := func(rev string) string {
		git(c, dir, "bisect", "reset")
		git(c, dir, "checkout", "--quiet", "--force", "--detach", rev)
		c.Fail(os.RemoveAll(filepath.Join(dir, "public")))
		if c.Run(dir, "go", "run", ".").Code != 0 {
			return "the program does not build"
		}
		pages, _ := filepath.Glob(filepath.Join(dir, "public", "*.html"))
		for _, page := range pages {
			if text, _ := os.ReadFile(page); strings.Contains(string(text), `href="form.html#trial"`) {
				return "the link is there"
			}
		}
		return "the link is gone"
	}
	if c.Run(dir, "git", "rev-parse", "--quiet", "--verify", rev+"^").Code != 0 {
		return "that is the very first commit"
	}
	return "In the commit before it, " + state(rev+"^") + ". In this one, " + state(rev) + "."
}

// look runs the script with the sh that Git brings along, as git bisect does.
func look(c *kit.C, dir string) kit.Result {
	return c.Run(dir, "git", "-c", "alias.look=!sh "+script, "look")
}

func git(c *kit.C, dir string, args ...string) {
	if r := c.Run(dir, "git", args...); r.Code != 0 {
		c.Fail(fmt.Errorf("git %s: %s", args[0], r.Out))
	}
}

// find returns the commit after march whose message begins with subject.
func find(c *kit.C, dir, subject string) string {
	r := c.Run(dir, "git", "log", "--format=%H %s", "origin/main")
	for line := range strings.Lines(r.Out) {
		number, text, _ := strings.Cut(strings.TrimSpace(line), " ")
		if strings.EqualFold(text, subject) {
			return number
		}
	}
	return ""
}

func subject(c *kit.C, dir, rev string) string {
	return strings.TrimSpace(c.Run(dir, "git", "log", "-1", "--format=%s", rev).Out)
}

func hash(text string) bool {
	return len(text) >= 7 && strings.Trim(strings.ToLower(text), "0123456789abcdef") == ""
}

// lines returns the last lines of a long text.
func lines(text string) string {
	all := strings.Split(strings.TrimSpace(text), "\n")
	return strings.Join(all[max(0, len(all)-6):], "\n")
}
