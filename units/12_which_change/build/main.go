// Command build makes the history of the music school's website. You do not
// have to read it for the unit. history.go gives the answer away.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/smithlings/toolinglings/internal/kit"
)

func main() { kit.Build(build) }

func build(r *kit.Repo) {
	for _, c := range history {
		for _, e := range c.edits {
			if err := apply(r, e); err != nil {
				fmt.Fprintf(os.Stderr, "%q: %v\n", c.message, err)
				os.Exit(kit.Broken)
			}
		}
		r.Commit(c.author, c.date, c.message)
		if c.tag != "" {
			r.Git("tag", c.tag)
		}
	}
}

func apply(r *kit.Repo, e edit) error {
	file := filepath.Join(r.Dir, filepath.FromSlash(e.file))
	switch {
	case e.old == "" && e.new == "":
		return os.Remove(file)
	case e.old == "":
		r.Write(e.file, e.new)
		return r.Err()
	}
	text, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	if strings.Count(string(text), e.old) != 1 {
		return fmt.Errorf("%s has %q %d times, want once", e.file, e.old, strings.Count(string(text), e.old))
	}
	to := e.file
	if e.to != "" {
		to = e.to
		if err := os.Remove(file); err != nil {
			return err
		}
	}
	r.Write(to, strings.Replace(string(text), e.old, e.new, 1))
	return r.Err()
}
