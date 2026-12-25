package main

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// typist types one line at a time. Before each line it can do something else,
// as a learner does in a second terminal.
type typist []func() string

func (t *typist) Read(p []byte) (int, error) {
	if len(*t) == 0 {
		return 0, io.EOF
	}
	line := (*t)[0]()
	*t = (*t)[1:]
	return copy(p, line+"\n"), nil
}

func TestTwoTerminals(t *testing.T) {
	root := bakery(t)
	enter := func() string { return "" }
	typing := &typist{
		enter,
		func() string { // this unit waits at its gate, and the other is finished elsewhere
			finish(t, root)
			do(t, root, day, "d\nn\nwhy\n80\nd\nn\nwhy\n80\n", "drill")
			put(t, filepath.Join(root, "journal", "units", "02_oven", "02_gate_guess.md"), "## How hot?\n200\n")
			return ""
		},
		enter,
	}
	var out bytes.Buffer
	if err := run([]string{"start", "oven"}, root, typing, &out, day); err != nil {
		t.Fatal(err)
	}
	contains(t, out.String(), "| 200", "last part of units/02_oven")
	list := do(t, root, day, "", "list")
	contains(t, list, "Too much bread                           finished", "The oven                                 finished")
	contains(t, do(t, root, day, "", "due"), "2027-04-01  not yet")
	contains(t, do(t, root, day, "", "drill"), "No drill for today")
}

// An older version could leave a first copy with nothing in it when it was
// stopped at the wrong moment, and then never filled it.
func TestEmptyFirstCopyIsFilled(t *testing.T) {
	root := bakery(t)
	put(t, filepath.Join(root, "journal", ".state", "first", "units", "01_bread", "02_gate_one.md"), "")
	out := finish(t, root)
	contains(t, out, "| I know the baker.")
	lacks(t, out, "You changed this later")
}

// Some editors save by moving the old file away and writing a new one. The
// runner must not put its empty questions over what they write, whether the
// case has changed or not.
func TestEditorSavesWhileTheRunnerLooks(t *testing.T) {
	root := bakery(t)
	shipped := filepath.Join(root, "units", "01_bread", "02_gate_one.md")
	do(t, root, day, "", "next", "bread")
	file := mine(root, "02_gate_one")
	j, err := openJournal(filepath.Join(root, "journal"))
	if err != nil {
		t.Fatal(err)
	}
	stop, done := make(chan struct{}), make(chan error, 1)
	go func() {
		for {
			select {
			case <-stop:
				done <- nil
				return
			default:
				if _, _, err := j.openGate("units/01_bread", "02_gate_one", shipped); err != nil {
					done <- err
					return
				}
			}
		}
	}()
	lost := 0
	for range 4000 {
		if err := os.Rename(file, file+"~"); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(filledOne), 0o644); err != nil {
			t.Fatal(err)
		}
		time.Sleep(50 * time.Microsecond)
		if get(t, file) != filledOne {
			lost++
		}
	}
	close(stop)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if lost > 0 {
		t.Errorf("%d of 4000 saves were overwritten", lost)
	}
}

func TestCreateFileNeverReplaces(t *testing.T) {
	for name, create := range map[string]func(string, string) error{"with links": createFile, "without links": createSlowly} {
		file := filepath.Join(t.TempDir(), "a.md")
		if err := create(file, "first"); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if err := create(file, "second"); !errors.Is(err, fs.ErrExist) {
			t.Errorf("%s: got %v, want fs.ErrExist", name, err)
		}
		put(t, file, "")
		if err := create(file, "third"); !errors.Is(err, fs.ErrExist) {
			t.Errorf("%s: an empty file is a file, too: %v", name, err)
		}
		left, err := os.ReadDir(filepath.Dir(file))
		if err != nil || len(left) != 1 || get(t, file) != "" {
			t.Errorf("%s: %v, %d files, %q in the file", name, err, len(left), get(t, file))
		}
	}
}

func TestFirstCopyIsNotReplaced(t *testing.T) {
	root := bakery(t)
	first := filepath.Join(root, "journal", ".state", "first", "units", "01_bread", "02_gate_one.md")
	put(t, first, filledOne)
	do(t, root, day, "", "next", "bread")
	put(t, mine(root, "02_gate_one"), strings.Replace(filledOne, "the baker", "nobody", 1))
	do(t, root, day, "", "next")
	if got := get(t, first); got != filledOne {
		t.Errorf("the first answers were replaced:\n%s", got)
	}
}
