// This program checks the unit: it asks the pretended service about the keys,
// and runs scripts/check-keys on clones into which it commits new dummy keys.
package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/smithlings/toolinglings/internal/kit"
)

func main() { kit.Main("10_leaked_key", check) }

// Keys are put together here, so that no complete one is in this file.
const (
	begins = "dummy-"
	old    = begins + "0a7Qm2Zr9Kd" + "4Wx8Tb3Vn6P"
	other  = begins + "Hs5Lp0Wq7Rt" + "2Yc9Vb4Nx8Zk"
)

type server struct {
	*kit.C
	repo string
}

// clone is the repository as the server has it: only what is in a commit.
func clone(c *kit.C) *server {
	s := &server{c, filepath.Join(c.Temp(), "repo")}
	s.git(c.Dir, "clone", "--quiet", "--no-hardlinks", filepath.Join(c.Dir, "repo"), s.repo)
	return s
}

func (s *server) git(dir string, args ...string) string {
	r := s.Run(dir, "git", args...)
	if r.Code != 0 {
		s.Fail(errors.New("git " + strings.Join(args, " ") + ": " + r.Out))
	}
	return r.Out
}

func (s *server) commit(name, text string) {
	file := filepath.Join(s.repo, name)
	s.Fail(errors.Join(os.MkdirAll(filepath.Dir(file), 0o755), os.WriteFile(file, []byte(text), 0o644)))
	s.git(s.repo, "add", "--force", name)
	s.git(s.repo, "commit", "--quiet", "--no-verify", "--message", "Change "+name)
}

func (s *server) read(name string) string {
	data, err := os.ReadFile(filepath.Join(s.repo, name))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		s.Fail(err)
	}
	return string(data)
}

func (s *server) keys() kit.Result { return s.Shell(s.repo, "./scripts/check-keys") }

func check(c *kit.C) {
	r := c.Run(filepath.Join(c.Dir, "repo"), "git", "status", "--porcelain")
	c.Must(r.Code == 0, "repo is still a Git repository", r.Out)
	c.Expect(strings.TrimSpace(r.Out) == "", "all your changes are in a commit, because the server sees nothing else", r.Out)

	// The key.
	work := c.Copy()
	asked := c.Shell(work, "./service/gale ask "+old)
	c.Expect(asked.Code != 0, "the key that was public opens nothing any more", "Gale still answers whoever has it: "+asked.Out)
	board := c.Shell(work, "./repo/scripts/forecast")
	c.Expect(board.Code == 0 && strings.Contains(board.Out, "wind"), "the board in the boat house still shows the wind", board.Out)
	history := c.Run(filepath.Join(work, "repo"), "git", "log", "--all", "--patch", "--no-color").Out
	valid := c.Shell(work, "./service/gale keys").Out
	for _, key := range strings.Fields(valid) {
		if key != old {
			c.Expect(!strings.Contains(history, key), "the new key is in no commit", "Gale knows a key that is also in the history of repo.")
		}
	}

	// The check on the server.
	s := clone(c)
	if script := s.read("scripts/check-keys"); strings.Contains(script, "betterleaks") {
		c.Need("betterleaks")
	} else {
		c.Need("gitleaks")
	}
	r = s.keys()
	c.Must(r.Code == 0, "scripts/check-keys is green for the repository as it is now", r.Out)
	s.commit("README.md", "# windboard\n\nThe board hangs next to the door.\n")
	r = s.keys()
	c.Expect(r.Code == 0, "and still green after a harmless commit", r.Out)

	red := func(what string, leak func(*server)) {
		s := clone(c)
		leak(s)
		r := s.keys()
		c.Expect(r.Code != 0, "scripts/check-keys is red for "+what, "It ended with 0:", r.Out)
	}
	red("a new key in a new file", func(s *server) { s.commit("board/start.sh", "GALE_API_KEY="+other+"\n") })
	red("a new key that the next commit takes out again", func(s *server) {
		s.commit("board/start.sh", "GALE_API_KEY="+other+"\n")
		s.commit("board/start.sh", "# the key is in settings.local\n")
		for range 20 { // a push can have many commits, and the key in the first
			s.git(s.repo, "commit", "--quiet", "--no-verify", "--allow-empty", "--message", "Something else")
		}
	})
	red("a new key in downloads.env, beside the checksum", func(s *server) {
		s.commit("downloads.env", s.read("downloads.env")+"CHART_API_KEY="+other+"\n")
	})
	red("a new key in settings.env, where the old one was", func(s *server) { s.commit("settings.env", "GALE_API_KEY="+other+"\n") })
}
