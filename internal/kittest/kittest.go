// Package kittest is for the tests of the units: it tries a check on stored
// answers, and runs the commands that the texts show.
package kittest

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/smithlings/toolinglings/internal/kit"
)

// place returns the root of the course and the folder of the unit. The test
// stands in units/NAME/check.
func place(t *testing.T) (root, unit string) {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	unit = filepath.Dir(wd)
	return filepath.Dir(filepath.Dir(unit)), unit
}

// Answers runs check on the files as shipped, which must not pass, and on
// every folder in testdata/sound and testdata/wrong. Such a folder is laid over
// a fresh copy of the practice files. When it holds apply.sh, that runs there
// afterwards, for answers that are commands. What the check has to say about a
// wrong answer stands next to its folder, in NAME.txt.
//
// An answer that cannot show anything on one system has a file such as
// NAME.windows.txt or NAME.darwin.txt with the reason. It is skipped there, and the
// reason is printed.
//
// With a track, the answers are in testdata/TRACK/sound and testdata/TRACK/wrong.
func Answers(t *testing.T, check func(*kit.C), track string) {
	t.Helper()
	root, unit := place(t)
	fresh := filepath.Join(t.TempDir(), "fresh")
	if err := kit.MakeWork(root, unit, fresh); err != nil {
		t.Fatal(err)
	}
	try := func(t *testing.T, answer string) (int, string) {
		work := filepath.Join(t.TempDir(), "work")
		if err := kit.CopyDir(work, filepath.Join(fresh, track)); err != nil {
			t.Fatal(err)
		}
		if answer != "" {
			lay(t, root, answer, work)
		}
		var out bytes.Buffer
		status := kit.Do(&kit.C{Root: root, Unit: unit, Dir: work, Track: track, Out: &out}, check)
		if status == kit.NotRun {
			t.Skip(out.String())
		}
		return status, out.String()
	}
	t.Run("as shipped", func(t *testing.T) {
		if status, out := try(t, ""); status != kit.NotYet {
			t.Errorf("status %d, want %d:\n%s", status, kit.NotYet, out)
		}
	})
	stored := filepath.Join("testdata", track)
	sound, wrong := folders(t, filepath.Join(stored, "sound")), folders(t, filepath.Join(stored, "wrong"))
	if len(sound) < 2 || len(wrong) < 1 {
		t.Errorf("%s has %d sound and %d wrong answers. It needs 2 and 1", stored, len(sound), len(wrong))
	}
	for _, answer := range sound {
		t.Run("sound "+filepath.Base(answer), func(t *testing.T) {
			if status, out := try(t, answer); status != kit.Good {
				t.Errorf("status %d, want %d:\n%s", status, kit.Good, out)
			}
		})
	}
	for _, answer := range wrong {
		t.Run("wrong "+filepath.Base(answer), func(t *testing.T) {
			if why, err := os.ReadFile(answer + "." + runtime.GOOS + ".txt"); err == nil {
				t.Skip(string(why))
			}
			want, err := os.ReadFile(answer + ".txt")
			if err != nil {
				t.Fatal(err)
			}
			status, out := try(t, answer)
			if status != kit.NotYet || !strings.Contains(out, strings.TrimSpace(string(want))) {
				t.Errorf("status %d, want %d and %q in:\n%s", status, kit.NotYet, strings.TrimSpace(string(want)), out)
			}
		})
	}
}

func folders(t *testing.T, dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var all []string
	for _, e := range entries {
		if e.IsDir() {
			all = append(all, filepath.Join(dir, e.Name()))
		}
	}
	return all
}

const script = "apply.sh"

func lay(t *testing.T, root, answer, work string) {
	t.Helper()
	err := filepath.WalkDir(answer, func(path string, e os.DirEntry, err error) error {
		if err != nil || e.IsDir() || e.Name() == script {
			return err
		}
		rel, err := filepath.Rel(answer, path)
		if err != nil {
			return err
		}
		to := filepath.Join(work, rel)
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(to, data, 0o755)
	})
	if err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(filepath.Join(answer, script))
	if os.IsNotExist(err) {
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	kit.Do(&kit.C{Root: root, Dir: work, Out: t.Output()}, func(c *kit.C) {
		if r := c.Run(work, "bash", "-e", "-c", string(text)); r.Code != 0 {
			t.Fatalf("%s ends with %d:\n%s", script, r.Code, r.Out)
		}
	})
}

// block is one command of a text, and the output that the text shows for it.
// A command in a comment such as <!-- test: rm x --> has no output to compare:
// the text tells the learner to do that by hand.
type block struct {
	file, command, want string
	silent              bool
}

func blocks(t *testing.T, unit string) []block {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(unit, "[0-9]*.md"))
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(files)
	var found []block
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		inside, current := false, -1
		for _, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
			command, isCommand := strings.CutPrefix(line, "$ ")
			hidden, isHidden := strings.CutPrefix(line, "<!-- test: ")
			switch {
			case strings.HasPrefix(line, "```"):
				inside, current = !inside, -1
			case isHidden:
				found = append(found, block{file: file, command: strings.TrimSuffix(hidden, " -->"), silent: true})
			case inside && isCommand:
				found = append(found, block{file: file, command: command})
				current = len(found) - 1
			case inside && current >= 0:
				found[current].want += line + "\n"
			}
		}
	}
	return found
}

// Blocks runs every line of the unit's texts that starts with "$ ", one after
// the other in a fresh copy of the practice files, and compares the output with
// the text. min guards against a text whose blocks are no longer found. Each
// name in needs is a tool of the unit, and without it the test is skipped.
func Blocks(t *testing.T, track string, min int, needs ...string) {
	t.Helper()
	root, unit := place(t)
	all := blocks(t, unit)
	if len(all) < min {
		t.Fatalf("found %d commands in the texts, want at least %d", len(all), min)
	}
	fresh := filepath.Join(t.TempDir(), "fresh")
	if err := kit.MakeWork(root, unit, fresh); err != nil {
		t.Fatal(err)
	}
	c := &kit.C{Root: root, Unit: unit, Dir: filepath.Join(fresh, track), Track: track, Out: t.Output()}
	if status := kit.Do(c, func(c *kit.C) {
		for _, name := range needs {
			c.Need(name)
		}
	}); status == kit.NotRun {
		t.Skip("a tool is missing")
	}
	kit.Do(c, func(c *kit.C) {
		for _, b := range all {
			r := c.Run(c.Dir, "bash", "-c", b.command)
			if !b.silent && trim(r.Out) != trim(b.want) {
				t.Errorf("%s: %s\nprints:\n%s\nthe text says:\n%s", b.file, b.command, trim(r.Out), trim(b.want))
			}
		}
	})
}

// trim takes out what may differ between a text and the output: the ends of lines,
// and on Windows the \ in the name of a file.
func trim(text string) string {
	if runtime.GOOS == "windows" {
		text = strings.ReplaceAll(text, `\`, "/")
	}
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " ")
	}
	return strings.Trim(strings.Join(lines, "\n"), "\n")
}
