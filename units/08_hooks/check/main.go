// This program checks the unit by making commits in copies of the learner's
// repository, with the hooks that a colleague would get, and by looking at
// what is in the commits afterwards.
package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/smithlings/toolinglings/internal/kit"
)

func main() { kit.Main("08_hooks", check) }

const (
	north = "tours/North Pier.txt"
	light = "tours/Lighthouse.txt"
	mole  = "tours/Old Mole.txt"
	early = "7.45 Coffee boat\n"
	neat  = "07:45 Coffee boat\n"
	later = "8.05 Whales, not decided yet\n"
	drawn = "drawn.log"
)

var configs = []string{"lefthook.yml", "lefthook.yaml", ".lefthook.yml", ".lefthook.yaml", "lefthook.toml", "lefthook.json", ".config/lefthook.yml"}

// desk is one copy of the repository, as on the computer of a colleague.
type desk struct {
	first bool // of all desks in this check
	*kit.C
	dir, head string
	both      string // said when there are two sets of hooks
	ignored   string // what Git says about a hook that it cannot start
}

func open(c *kit.C, first bool) *desk {
	d := &desk{C: c, dir: c.Copy(), first: first}
	// The drawing only leaves a mark here, so that no check waits for it.
	d.write("scripts/draw", "#!/bin/sh\necho drawn >> \"$(git rev-parse --git-dir)/"+drawn+"\"\n")
	d.write(".gitattributes", "* -text\n")
	// The learner has tried things out in tours/, so the check brings its own.
	c.Fail(os.RemoveAll(filepath.Join(d.dir, "tours")))
	d.write(north, "08:30 Ferry to the island\n09:15 Seals, in good weather\n")
	d.write(light, "10:30 Lighthouse\n")
	d.write(mole, "9.15 Fishing (ask Piet)\n")
	d.must("git", "add", "--all", "scripts/draw", ".gitattributes", "tours")
	d.must("git", "commit", "--quiet", "--no-verify", "--allow-empty", "--message", "stand-ins for the tours and the drawing")
	if slices.ContainsFunc(configs, func(name string) bool { return d.read(name) != "" }) {
		c.Need("lefthook")
		r := c.Run(d.dir, "lefthook", "install", "--force")
		if r.Code != 0 {
			c.Must(false, "lefthook can read its settings", r.Out)
		}
		if d.first {
			r := c.Run(d.dir, "lefthook", "validate")
			c.Expect(r.Code == 0, "lefthook knows all settings in your file", r.Out)
		}
		if path := c.Run(c.Dir, "git", "config", "core.hooksPath"); path.Code == 0 {
			d.both = "There is a file with settings for lefthook, so its hooks were used here, and not those in " + strings.TrimSpace(path.Out) + "."
		}
	}
	d.head = d.rev()
	return d
}

func (d *desk) must(name string, args ...string) string {
	r := d.Run(d.dir, name, args...)
	if r.Code != 0 {
		d.Fail(errors.New(name + " " + strings.Join(args, " ") + ": " + r.Out))
	}
	return r.Out
}

func (d *desk) rev() string { return strings.TrimSpace(d.must("git", "rev-parse", "HEAD")) }

func (d *desk) write(name, text string) {
	file := filepath.Join(d.dir, name)
	d.Fail(errors.Join(os.MkdirAll(filepath.Dir(file), 0o755), os.WriteFile(file, []byte(text), 0o755)))
}

func (d *desk) read(name string) string {
	data, err := os.ReadFile(filepath.Join(d.dir, name))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		d.Fail(err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

func (d *desk) add(name, text string) { d.write(name, d.read(name)+text) }

// commit commits what is staged. done says whether the hooks let it through.
func (d *desk) commit() (done bool, out string) {
	r := d.Run(d.dir, "git", "commit", "--quiet", "--message", "Change the tours")
	for line := range strings.Lines(r.Out) {
		if strings.Contains(line, "hook was ignored") {
			d.ignored = "Git says: " + strings.TrimPrefix(line, "hint: ")
		}
	}
	return d.rev() != d.head, r.Out
}

func (d *desk) committed(name string) string {
	return strings.ReplaceAll(d.Run(d.dir, "git", "show", "HEAD:"+name).Out, "\r\n", "\n")
}

func (d *desk) touched() []string {
	out := strings.TrimSpace(d.must("git", "-c", "core.quotePath=false", "diff", "--name-only", d.head, "HEAD"))
	if out == "" {
		return nil
	}
	return strings.Split(out, "\n")
}

func check(c *kit.C) {
	r := c.Run(c.Dir, "git", "rev-parse", "--git-dir")
	c.Must(r.Code == 0 && strings.TrimSpace(r.Out) == ".git", "your folder is still a Git repository", r.Out)

	// Something untidy, in a name without and with a space.
	for _, name := range []string{light, north} {
		d := open(c, name == light)
		d.add(name, early)
		d.must("git", "add", name)
		done, _ := d.commit()
		c.Expect(!done || !strings.Contains(d.committed(name), early), "a time like 7.45 in \""+name+"\" does not get into a commit",
			"The commit was made, and it has the line: "+early, d.both, d.ignored)
		if !done {
			// Whoever is stopped tidies up and tries again.
			d.write(name, strings.ReplaceAll(d.read(name), early, neat))
			d.must("git", "add", name)
			done, out := d.commit()
			c.Expect(done, "after tidying up, the commit of \""+name+"\" goes through", out)
		}
	}

	// A file that is staged in part.
	d := open(c, false)
	d.add(light, early)
	d.must("git", "add", light)
	d.add(light, later)
	done, _ := d.commit()
	in, disk := d.committed(light), d.read(light)
	c.Expect(!strings.Contains(in, "Whales"), "a line that was not staged stays out of the commit", "The commit has a line about whales, which was only on the disk.")
	c.Expect(!done || !strings.Contains(in, early), "in a file staged in part, a time like 7.45 does not get through", "The commit was made, and it has the line: "+early)
	c.Expect(strings.Contains(disk, "Whales"), "and what was not staged is still on the disk", "The line about whales is gone from the disk.")

	d = open(c, false)
	d.add(light, neat)
	d.must("git", "add", light)
	d.add(light, later)
	done, out := d.commit()
	c.Expect(done, "a tidy file goes through, although there is unfinished work in it on the disk", out)
	c.Expect(strings.Contains(d.read(light), "Whales"), "and the unfinished work is still there", "The line about whales is gone from the disk.")

	// Everything around the commit.
	d = open(c, false)
	d.add(north, neat)
	d.must("git", "add", north)
	d.add(light, later)
	d.write("tours/New Pier.txt", later)
	old := d.read(mole)
	done, out = d.commit()
	c.Expect(done, "a tidy change goes through while \""+mole+"\" is as it is", out)
	c.Expect(!done || slices.Equal(d.touched(), []string{north}), "a commit has only the files that you have staged", "In the commit are:", strings.Join(d.touched(), "\n"))
	c.Expect(d.read(mole) == old && strings.Contains(d.read(light), later) && d.read("tours/New Pier.txt") == later,
		"files that you did not stage are not changed", "One of them is different after the commit.")

	d = open(c, false)
	d.must("git", "rm", "--quiet", light)
	done, out = d.commit()
	c.Expect(done, "deleting a file goes through", out)

	// The drawing.
	d = open(c, false)
	d.add("README.md", "\nMore.\n")
	d.must("git", "add", "README.md")
	done, out = d.commit()
	c.Expect(done, "a change that has nothing to do with tours goes through", out)
	log := ".git/" + drawn
	c.Expect(d.read(log) == "", "nobody waits for the drawing when making a commit", "scripts/draw ran during the commit.")
	remote := filepath.Join(c.Temp(), "remote.git")
	d.must("git", "init", "--quiet", "--bare", remote)
	d.write(log, "")
	pushed := c.Run(d.dir, "git", "push", "--quiet", remote, "HEAD:main")
	c.Expect(pushed.Code == 0, "a push goes through", pushed.Out)
	c.Expect(d.read(log) != "", "the plan is drawn before a push", "scripts/draw did not run.")
}
