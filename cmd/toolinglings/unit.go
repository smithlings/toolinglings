package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf16"
)

const (
	unitsDir   = "units"
	authorFile = "AUTHOR.md"
	factsEnd   = ".facts.md"
)

// others are the names in a unit's folder that are not texts.
// guides/writing-units.md says what is in them.
var others = []string{authorFile, "practice", "build", "check", "tools.json", "npm"}

var (
	unitName = regexp.MustCompile(`^\d\d_[a-z0-9_]+$`)
	partName = regexp.MustCompile(`^\d\d_[a-z0-9_]+\.md$`)
)

// part is one numbered Markdown file of a unit.
type part struct {
	name  string // file name without .md
	path  string
	gate  bool
	facts string // path of the facts file, or ""
}

// unit is one folder in units/.
type unit struct {
	id      string // such as units/09_changelog
	dir     string
	title   string
	parts   []part
	strange []string // names the runner does not know, for verify
}

func (u *unit) index(name string) int {
	return slices.IndexFunc(u.parts, func(p part) bool { return p.name == name })
}

// loadUnits reads the units below root, in the order of their numbers.
func loadUnits(root string) ([]*unit, error) {
	entries, err := os.ReadDir(filepath.Join(root, unitsDir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var units []*unit
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		u, err := loadUnit(root, path.Join(unitsDir, e.Name()))
		if err != nil {
			return nil, err
		}
		units = append(units, u)
	}
	return units, nil
}

func loadUnit(root, id string) (*unit, error) {
	u := &unit{id: id, dir: filepath.Join(root, filepath.FromSlash(id))}
	if !unitName.MatchString(path.Base(id)) {
		u.strange = append(u.strange, id+": a folder name looks like 09_changelog")
	}
	entries, err := os.ReadDir(u.dir)
	if err != nil {
		return nil, err
	}
	facts := map[string]string{}
	for _, e := range entries {
		name, file := e.Name(), filepath.Join(u.dir, e.Name())
		switch {
		case slices.Contains(others, name):
		case strings.HasSuffix(name, factsEnd):
			facts[strings.TrimSuffix(name, factsEnd)] = file
		case !e.IsDir() && partName.MatchString(name):
			name = strings.TrimSuffix(name, ".md")
			u.parts = append(u.parts, part{name: name, path: file, gate: strings.HasPrefix(name[3:], "gate_")})
		default:
			u.strange = append(u.strange, name+": the runner does not know this file")
		}
	}
	for i := range u.parts {
		u.parts[i].facts = facts[u.parts[i].name]
		delete(facts, u.parts[i].name)
	}
	for name := range facts {
		u.strange = append(u.strange, name+factsEnd+": there is no part with this name")
	}
	slices.Sort(u.strange)
	if len(u.parts) > 0 {
		text, err := readText(u.parts[0].path)
		if err != nil {
			return nil, err
		}
		u.title = title(text)
	}
	return u, nil
}

// findUnit returns the unit whose id contains name, if there is exactly one.
func findUnit(units []*unit, name string) (*unit, error) {
	name = strings.Trim(filepath.ToSlash(name), "/")
	var found []*unit
	var ids []string
	for _, u := range units {
		if u.id == name || path.Base(u.id) == name {
			return u, nil
		}
		if strings.Contains(u.id, name) {
			found, ids = append(found, u), append(ids, u.id)
		}
	}
	switch len(found) {
	case 1:
		return found[0], nil
	case 0:
		return nil, fmt.Errorf("nothing here is called %q. The command list shows all names", name)
	}
	return nil, fmt.Errorf("%q could be %s. Please type more of the name", name, strings.Join(ids, " or "))
}

// title returns the text of the first "# " heading.
func title(text string) string {
	for line := range strings.Lines(text) {
		if t, ok := strings.CutPrefix(line, "# "); ok {
			return strings.TrimSpace(t)
		}
	}
	return ""
}

// fromUTF16 turns the format that some Windows editors save into normal text.
// Such a file begins with a mark. All others come back unchanged.
func fromUTF16(data []byte) string {
	var order binary.ByteOrder
	switch {
	case bytes.HasPrefix(data, []byte{0xff, 0xfe}):
		order = binary.LittleEndian
	case bytes.HasPrefix(data, []byte{0xfe, 0xff}):
		order = binary.BigEndian
	default:
		return string(data)
	}
	units := make([]uint16, len(data)/2)
	for i := range units {
		units[i] = order.Uint16(data[2*i:])
	}
	return string(utf16.Decode(units))
}

// readText reads a file with the line ends and the byte order mark that
// some editors add taken away.
func readText(file string) (string, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}
	text := strings.TrimPrefix(fromUTF16(data), "\ufeff")
	return strings.ReplaceAll(text, "\r\n", "\n"), nil
}
