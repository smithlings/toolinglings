package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	journalDir = "journal"
	stateDir   = ".state"
)

// journal is the learner's folder: their texts, and in .state what the
// runner notes for itself.
type journal struct {
	dir   string
	state state
}

type state struct {
	Last      string                  `json:"last,omitempty"`
	Units     map[string]*progress    `json:"units"`
	Decisions []*decision             `json:"decisions,omitempty"`
	Drills    map[string]*drillRecord `json:"drills"`
	Sure      []sureAnswer            `json:"sure,omitempty"`
}

type progress struct {
	Passed   []string `json:"passed"` // names of parts, so that added parts move nobody
	Skipped  []string `json:"skipped,omitempty"`
	Finished string   `json:"finished,omitempty"`
	Checked  string   `json:"checked,omitempty"` // the day on which check was content
}

type decision struct {
	Unit   string `json:"unit"`
	Gate   string `json:"gate"`
	Date   string `json:"date"`
	Closed string `json:"closed,omitempty"`
	Again  bool   `json:"again,omitempty"` // the date comes from a look back, not from the gate
}

func openJournal(dir string) (*journal, error) {
	j := &journal{dir: dir}
	return j, j.reload()
}

// reload reads what the runner has noted, also from another terminal.
func (j *journal) reload() error {
	file := j.statePath("progress.json")
	data, err := os.ReadFile(file)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	var s state
	if err == nil {
		if err := json.Unmarshal(data, &s); err != nil {
			return fmt.Errorf("%s cannot be read (%w). Your texts are safe. Repair that file, or move it away to start the units again", file, err)
		}
	}
	if s.Units == nil {
		s.Units = map[string]*progress{}
	}
	if s.Drills == nil {
		s.Drills = map[string]*drillRecord{}
	}
	j.state = s
	return nil
}

// writing is held while a file is written, so that Ctrl+C waits for that.
var writing sync.Mutex

// update changes what the runner has noted. It reads it again before, because
// another terminal may have written in the meantime.
func (j *journal) update(change func(*state)) error {
	writing.Lock()
	defer writing.Unlock()
	unlock, err := j.lock()
	if err != nil {
		return err
	}
	defer unlock()
	if err := j.reload(); err != nil {
		return err
	}
	change(&j.state)
	data, err := json.MarshalIndent(j.state, "", "  ")
	if err != nil {
		return err
	}
	return replaceFile(j.statePath("progress.json"), string(data)+"\n")
}

const (
	lockTries = 500
	lockPause = 10 * time.Millisecond
	// A lock is held for a few milliseconds. One that is this old was left
	// by a runner that was killed.
	lockLost = 10 * time.Second
)

func (j *journal) lock() (unlock func(), err error) {
	file := j.statePath("lock")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return nil, err
	}
	for range lockTries {
		f, err := os.OpenFile(file, os.O_CREATE|os.O_EXCL, 0o644)
		if err == nil {
			return func() { os.Remove(file) }, f.Close()
		}
		if !errors.Is(err, fs.ErrExist) {
			return nil, err
		}
		if info, err := os.Stat(file); err == nil && time.Since(info.ModTime()) > lockLost {
			os.Remove(file)
			continue
		}
		time.Sleep(lockPause)
	}
	return nil, fmt.Errorf("another runner is writing for too long. If none is open, delete %s", file)
}

func (j *journal) statePath(parts ...string) string {
	return filepath.Join(append([]string{j.dir, stateDir}, parts...)...)
}

func (s *state) unit(id string) *progress {
	p := s.Units[id]
	if p == nil {
		p = &progress{}
		s.Units[id] = p
	}
	return p
}

func (j *journal) progress(u *unit) *progress { return j.state.unit(u.id) }

// position is the index of the part the learner is at: the one after the last
// part they passed.
func (j *journal) position(u *unit) int {
	at := 0
	if p := j.state.Units[u.id]; p != nil {
		for i, part := range u.parts {
			if slices.Contains(p.Passed, part.name) {
				at = i + 1
			}
		}
	}
	return at
}

func (j *journal) started(u *unit) bool {
	p := j.state.Units[u.id]
	return p != nil && len(p.Passed) > 0
}

func (j *journal) answerFile(unitID, gate string) string {
	return filepath.Join(j.dir, filepath.FromSlash(unitID), gate+".md")
}

func (j *journal) givenFile(unitID, gate string) string {
	return j.statePath("given", filepath.FromSlash(unitID), gate+".md")
}

func (j *journal) firstFile(unitID, gate string) string {
	return j.statePath("first", filepath.FromSlash(unitID), gate+".md")
}

// openGate makes sure that the learner has a file for the gate. That file is
// theirs: it is created when there is none, and never replaced. newer is set
// when the author has changed the questions since the learner got them, and
// untouched when the learner has not written anything into the old ones.
func (j *journal) openGate(unitID, gate, shippedPath string) (newer, untouched bool, err error) {
	shipped, err := readText(shippedPath)
	if err != nil {
		return false, false, err
	}
	answer, given := j.answerFile(unitID, gate), j.givenFile(unitID, gate)
	if err := createFile(answer, shipped); err != nil && !errors.Is(err, fs.ErrExist) {
		return false, false, err
	}
	old, err := readText(given)
	if errors.Is(err, fs.ErrNotExist) {
		// The gate is new, or .state was deleted and the text was kept.
		return false, false, writeFile(given, shipped)
	}
	if err != nil || old == shipped {
		return false, false, err
	}
	mine, err := readText(answer)
	if err != nil && !errors.Is(err, fs.ErrNotExist) { // an editor may just be saving
		return false, false, err
	}
	if mine == shipped {
		return false, false, writeFile(given, shipped)
	}
	return true, mine == old, nil
}

// checkGate checks the learner's file against the questions they got. It also
// returns the text that it has checked.
func (j *journal) checkGate(unitID, gate, today string) (result, string, error) {
	given, err := readText(j.givenFile(unitID, gate))
	if err != nil {
		return result{}, "", err
	}
	mine, err := readText(j.answerFile(unitID, gate))
	if err != nil {
		return result{}, "", err
	}
	return check(parseGate(given), mine, today), mine, nil
}

// keepFirst stores the learner's answers as their first ones, once.
func (j *journal) keepFirst(unitID, gate, mine string) error {
	first := j.firstFile(unitID, gate)
	err := createFile(first, mine)
	if !errors.Is(err, fs.ErrExist) {
		return err
	}
	kept, err := readText(first)
	// Nothing in it is not a first answer, but a copy that was cut short.
	if err == nil && strings.TrimSpace(kept) == "" {
		return writeFile(first, mine)
	}
	return err
}

// firstAnswers returns the questions the learner got and their first answers.
func (j *journal) firstAnswers(unitID, gate string) ([]question, map[string]string, error) {
	given, err := readText(j.givenFile(unitID, gate))
	if err != nil {
		return nil, nil, err
	}
	mine, err := readText(j.firstFile(unitID, gate))
	if err != nil {
		return nil, nil, err
	}
	questions := parseGate(given)
	return questions, sections(questions, mine), nil
}

// writeFile puts a whole file in place or leaves the old one, also when it is
// stopped in the middle or the disk is full. It is for the runner's own notes
// in .state. Files of the learner are made with createFile.
func writeFile(file, text string) error {
	writing.Lock()
	defer writing.Unlock()
	return replaceFile(file, text)
}

func replaceFile(file, text string) error {
	whole, err := besideFile(file, text)
	if err != nil {
		return err
	}
	if err := os.Rename(whole, file); err != nil {
		os.Remove(whole)
		return err
	}
	return nil
}

// createFile makes a whole file, and fails with fs.ErrExist when there is one,
// whoever made it and however short a time ago.
func createFile(file, text string) error {
	writing.Lock()
	defer writing.Unlock()
	if _, err := os.Lstat(file); err == nil {
		return fs.ErrExist
	}
	whole, err := besideFile(file, text)
	if err != nil {
		return err
	}
	defer os.Remove(whole)
	// A link refuses a name that is taken. A rename would not.
	if err := os.Link(whole, file); err == nil || errors.Is(err, fs.ErrExist) {
		return err
	}
	return createSlowly(file, text)
}

// createSlowly is for disks without links. A full disk can cut the file short.
func createSlowly(file, text string) error {
	f, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = f.WriteString(text)
	return errors.Join(err, f.Close())
}

// besideFile writes text to a new file with another name in the same folder.
func besideFile(file, text string) (string, error) {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return "", err
	}
	f, err := os.CreateTemp(filepath.Dir(file), "."+filepath.Base(file)+".*")
	if err != nil {
		return "", err
	}
	_, err = f.WriteString(text)
	if err = errors.Join(err, f.Chmod(0o644), f.Close()); err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

func slashed(file string) string {
	if wd, err := os.Getwd(); err == nil {
		if rel, err := filepath.Rel(wd, file); err == nil && !strings.HasPrefix(rel, "..") {
			file = rel
		}
	}
	return filepath.ToSlash(file)
}
