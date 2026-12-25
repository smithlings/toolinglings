package main

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/smithlings/toolinglings/internal/kit"
	"github.com/smithlings/toolinglings/internal/kittest"
)

func TestAnswers(t *testing.T) { kittest.Answers(t, check, "") }

func TestTexts(t *testing.T) { kittest.Blocks(t, "", 5) }

// TestNothingIsDeleted runs what we ship, in the ways that would hurt with a
// real rm, and compares every file before and after.
func TestNothingIsDeleted(t *testing.T) {
	outside := t.TempDir()
	home, work := filepath.Join(outside, "home"), filepath.Join(outside, "work")
	for _, dir := range []string{outside, home, filepath.Join(home, "photos")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"1.tar", "2.tar", "3.tar", "4.tar", "5.tar", "a b.tar", "letter.txt"} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := kit.CopyDir(work, filepath.Join("..", "practice")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"tidy.sh", "gone"} {
		data, err := os.ReadFile(filepath.Join(work, name))
		if err != nil {
			t.Fatal(err)
		}
		if word := deletes.FindString(comment.ReplaceAllString(string(data), "")); word != "" {
			t.Errorf("%s has %s in it", name, word)
		}
	}
	if word := deletes.FindString(comment.ReplaceAllString(gone, "")); word != "" {
		t.Errorf("the check's gone has %s in it", word)
	}
	before := files(t, outside)
	for _, line := range []string{
		`sh "$work/tidy.sh"`,
		`sh "$work/tidy.sh" ""`,
		`sh "$work/tidy.sh" /no/such/folder`,
		`sh "$work/tidy.sh" "$HOME"`,
		`sh "$work/tidy.sh" ..`,
		`sh "$work/gone" -rf "$HOME" "$HOME"/* ..`,
		`sh "$work/gone" -rf /`,
		`sh "$work/gone" -- *`,
	} {
		cmd := exec.Command("sh", "-c", line)
		cmd.Dir = filepath.Join(home, "photos")
		cmd.Env = append(os.Environ(), "HOME="+home, "work="+work)
		out, err := cmd.CombinedOutput()
		t.Logf("%s: %v\n%s", line, err, out)
	}
	// The sh on Windows has a name of its own for the folder.
	ask := exec.Command("sh", "-c", `cd "$HOME" && pwd`)
	ask.Env = append(os.Environ(), "HOME="+home)
	name, err := ask.Output()
	if err != nil {
		t.Fatal(err)
	}
	written, err := os.ReadFile(filepath.Join(work, "gone.txt"))
	if err != nil || !strings.Contains(string(written), strings.TrimSpace(string(name))+"/") {
		t.Errorf("gone.txt should name the files that a real rm would have taken: %v\n%s", err, written)
	}
	after := files(t, outside)
	for name, text := range before {
		if after[name] != text {
			t.Errorf("%s was %q and is %q", name, text, after[name])
		}
	}
	for name := range after {
		if _, old := before[name]; !old && filepath.Dir(name) != work {
			t.Errorf("%s is new", name)
		}
	}
}

func files(t *testing.T, dir string) map[string]string {
	t.Helper()
	all := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() {
			all[path] = "a folder"
			return nil
		}
		data, err := os.ReadFile(path)
		all[path] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return all
}
