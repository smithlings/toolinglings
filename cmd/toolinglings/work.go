package main

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/smithlings/toolinglings/internal/kit"
)

const workDir = "work"

func (p *player) workOf(u *unit) string { return filepath.Join(p.work, path.Base(u.id)) }

// giveWork gives the learner their own copy of the practice files. It leaves a
// copy that is there alone, whatever is in it.
func (p *player) giveWork(u *unit) error {
	work := p.workOf(u)
	if _, err := os.Lstat(work); err == nil || !kit.HasWork(u.dir) {
		return nil
	}
	if err := kit.MakeWork(p.root, u.dir, work); err != nil {
		return err
	}
	p.say("Your files for this unit are in %s. To begin again, give that folder another name.", slashed(work))
	return nil
}

// names reads a unit and a track from the words after a command.
func (p *player) names(args []string) (*unit, string, error) {
	if len(args) == 0 || len(args) > 2 {
		return nil, "", errors.New("please name one unit. The command list shows the names")
	}
	u, err := findUnit(p.units, args[0])
	if err != nil {
		return nil, "", err
	}
	tracks := kit.Tracks(u.dir)
	switch {
	case len(args) == 1:
		return u, "", nil
	case len(tracks) == 0:
		return nil, "", fmt.Errorf("%s has no tracks. Leave %q out", u.id, args[1])
	case !slices.Contains(tracks, args[1]):
		return nil, "", fmt.Errorf("%s has the tracks %s, and no %q", u.id, strings.Join(tracks, ", "), args[1])
	}
	return u, args[1], nil
}

func whichTrack(u *unit, command string) error {
	return fmt.Errorf("which track? For example: %s %s %s. There are %s", command, path.Base(u.id), kit.Tracks(u.dir)[0], strings.Join(kit.Tracks(u.dir), ", "))
}

func (p *player) check(args []string) error {
	u, track, err := p.names(args)
	if err != nil {
		return err
	}
	if !kit.HasCheck(u.dir) {
		p.say("There is nothing to check by machine in %s. start %s shows its texts.", u.id, path.Base(u.id))
		return nil
	}
	if track == "" && len(kit.Tracks(u.dir)) > 0 {
		return whichTrack(u, "check")
	}
	if err := p.giveWork(u); err != nil {
		return err
	}
	root, err := filepath.Abs(p.root)
	if err != nil {
		return err
	}
	work, err := filepath.Abs(filepath.Join(p.workOf(u), track))
	if err != nil {
		return err
	}
	if _, err := os.Stat(work); err != nil {
		return fmt.Errorf("%s is gone. Give %s another name, and check makes a new one", slashed(work), slashed(p.workOf(u)))
	}
	status, err := kit.RunCheck(root, filepath.Join(root, filepath.FromSlash(u.id)), work, track, os.Stdout)
	if err != nil {
		return err
	}
	switch status {
	case kit.Good:
		if err := p.journal.update(func(s *state) { s.unit(u.id).Checked = p.today() }); err != nil {
			return err
		}
		p.say("\nAll of this holds. The check tried what it knows, and there may be cases it does not know.")
		return nil
	case kit.NotYet:
		return errors.New("\nNot yet. Your files were not changed")
	case kit.NotRun:
		return errors.New("\nNothing was checked, so this is no result")
	}
	return errors.New("\nThe check broke, so this is no result")
}

// setup names the tools of a unit, fetches those that are missing after a yes
// for each, or removes what it has fetched before.
func (p *player) setup(args []string) error {
	remove, yes := false, false
	var words []string
	for _, a := range args {
		switch {
		case a == "--remove":
			remove = true
		case a == "--yes":
			yes = true
		case strings.HasPrefix(a, "-"):
			return fmt.Errorf("setup does not know %s. It knows --yes and --remove", a)
		default:
			words = append(words, a)
		}
	}
	u, track, err := p.names(words)
	if err != nil {
		return err
	}
	tools, err := kit.Tools(u.dir)
	if err != nil {
		return err
	}
	if track == "" && len(kit.Tracks(u.dir)) > 0 && !yes && !remove {
		return whichTrack(u, "setup")
	}
	if track != "" {
		tools = kit.For(tools, track)
	}
	if len(tools) == 0 {
		p.say("%s needs no tool besides Go and git.", u.id)
		return nil
	}
	if remove {
		return p.removeTools(u, tools, yes)
	}
	missing, fetched := 0, false
	for _, t := range tools {
		if own, version := kit.Find(p.root, t); own != "" {
			p.say("%s %s is there: %s", t.Name, version, slashed(own))
			fetched = fetched || kit.Fetched(p.root, t)
			continue
		} else if version != "" {
			p.say("Found %s. That is another version than this unit was tried with.", version)
		}
		if t.Kind == "own" {
			missing++
			p.say("%s is missing. This course does not install it. See %s", t.Wants(), t.Page)
			continue
		}
		p.say("\n%s %s, %s\n  what for  %s\n  licence   %s\n  size      %s\n  goes to   %s, and nowhere else",
			t.Name, t.Version, t.Page, t.Why, t.License, t.Size, slashed(filepath.Dir(kit.Bin(p.root))))
		if t.Instead != "" {
			p.say("  You can take it instead of %s. One of the two is enough.", t.Instead)
		}
		if !yes {
			answer, ok := p.ask("Fetch it? yes or no: ", "Please type yes or no.", yesOrNo)
			if !ok || strings.HasPrefix(strings.ToLower(answer), "n") {
				if t.Instead != "" {
					p.say("Not fetched.")
					continue
				}
				p.say("Nothing was fetched. The texts of the unit work without it, and check says \"not run\".")
				missing++
				continue
			}
		}
		if err := kit.Fetch(p.root, u.dir, t); err != nil {
			return err
		}
		own, version := kit.Find(p.root, t)
		if own == "" {
			return fmt.Errorf("%s was fetched and does not start here", t.Name)
		}
		fetched = true
		p.say("%s %s is there now. Its checksum was right.", t.Name, version)
	}
	if fetched {
		bin, err := filepath.Abs(kit.Bin(p.root))
		if err != nil {
			return err
		}
		p.say("\nTo use what is in %s by name, type this once in each terminal:\n  export PATH=\"%s:$PATH\"", slashed(bin), filepath.ToSlash(bin))
	}
	if missing > 0 {
		return fmt.Errorf("missing: %d of %d tools", missing, len(tools))
	}
	return nil
}

func yesOrNo(s string) bool {
	switch strings.ToLower(s) {
	case "y", "yes", "n", "no":
		return true
	}
	return false
}

func (p *player) removeTools(u *unit, tools []kit.Tool, yes bool) error {
	removed := 0
	for _, t := range tools {
		if t.Kind == "own" || !kit.Fetched(p.root, t) {
			continue
		}
		if others := p.alsoNeed(u, t.Name); len(others) > 0 {
			p.say("%s is also used by %s.", t.Name, strings.Join(others, ", "))
		}
		if !yes {
			answer, ok := p.ask(fmt.Sprintf("Delete %s from %s? yes or no: ", t.Name, slashed(kit.Bin(p.root))), "Please type yes or no.", yesOrNo)
			if !ok || strings.HasPrefix(strings.ToLower(answer), "n") {
				continue
			}
		}
		if err := kit.Remove(p.root, t); err != nil {
			return err
		}
		removed++
	}
	p.say("Deleted: %d. Your work and your own tools were not touched.", removed)
	return nil
}

func (p *player) alsoNeed(u *unit, tool string) []string {
	var names []string
	for _, other := range p.units {
		tools, err := kit.Tools(other.dir)
		if err == nil && other != u && slices.ContainsFunc(tools, func(t kit.Tool) bool { return t.Name == tool }) {
			names = append(names, path.Base(other.id))
		}
	}
	return names
}
