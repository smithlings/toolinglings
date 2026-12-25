package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/smithlings/toolinglings/internal/kit"
)

const (
	gatesMax = 3
	widthMax = 80
	// A quarter of the drills must have nothing wrong, once there are enough
	// of them to count.
	nothingEvery = 4
)

// authorParts are the headings of AUTHOR.md. guides/writing-units.md says what
// belongs under each.
var authorParts = []string{
	"What the learner asks next time",
	"When the tool is not worth it",
	"What the check accepts and refuses",
	"What was tried, and what was not",
	"What is invented",
	"Sources and when they were checked",
}

var fileLink = regexp.MustCompile(`\]\(([^)#\s]+)[^)]*\)`)

// verify checks the content for authors. It reports every problem it finds.
func verify(root string, units []*unit, name string, out io.Writer, now time.Time) error {
	if name != "" {
		u, err := findUnit(units, name)
		if err != nil {
			return err
		}
		units = []*unit{u}
	}
	bad := 0
	report := func(what string, problems []string) {
		if len(problems) == 0 {
			fmt.Fprintf(out, "ok    %s\n", what)
			return
		}
		bad += len(problems)
		fmt.Fprintf(out, "BAD   %s\n", what)
		for _, problem := range problems {
			fmt.Fprintf(out, "        %s\n", problem)
		}
	}
	for _, u := range units {
		problems, err := checkUnit(root, u)
		if err != nil {
			return err
		}
		if len(problems) == 0 {
			if problems, err = walk(root, u, now); err != nil {
				return err
			}
		}
		report(u.id, problems)
	}
	if name == "" {
		what, problems := checkDrills(root, units)
		report(what, problems)
		text, err := readText(filepath.Join(root, filepath.FromSlash(lookBack)))
		if err != nil {
			problems = []string{err.Error()}
		} else {
			problems = checkQuestions(parseGate(text), text)
		}
		report(lookBack, problems)
	}
	if bad > 0 {
		return fmt.Errorf("%s found", count(bad, "problem"))
	}
	return nil
}

func checkUnit(root string, u *unit) ([]string, error) {
	problems := slices.Clone(u.strange)
	add := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }
	if len(u.parts) < 2 || u.parts[0].gate || u.parts[len(u.parts)-1].gate {
		add("a unit starts and ends with a text")
		return problems, nil
	}
	if u.title == "" {
		add("%s.md has no title, a line that starts with #", u.parts[0].name)
	}
	gates, prefixes := 0, map[string]bool{}
	shownFirst, shownUnasked := map[string]bool{}, map[string]bool{}
	for i, part := range u.parts {
		text, err := readText(part.path)
		if err != nil {
			return nil, err
		}
		if prefixes[part.name[:2]] {
			add("%s.md: two parts have the number %s", part.name, part.name[:2])
		}
		prefixes[part.name[:2]] = true
		for _, problem := range append(checkText(part.path, text), checkElsewhere(root, text)...) {
			add("%s.md: %s", part.name, problem)
		}
		if part.gate {
			gates++
			questions := parseGate(text)
			for _, problem := range append(checkQuestions(questions, text), checkFacts(part, questions)...) {
				add("%s.md: %s", part.name, problem)
			}
			continue
		}
		for n, line := range strings.Split(text, "\n") {
			if !strings.Contains(line, "{{") {
				continue
			}
			m := insert.FindStringSubmatch(strings.TrimSpace(line))
			if m == nil {
				add("%s.md line %d: write {{first NAME}} or {{not asked NAME}} on a line of its own", part.name, n+1)
				continue
			}
			j := u.index(m[2])
			switch {
			case j < 0 || !u.parts[j].gate || j > i:
				add("%s.md line %d: %s is not a gate before this part", part.name, n+1, m[2])
			case m[1] == "first":
				shownFirst[m[2]] = true
			case u.parts[j].facts == "":
				add("%s.md line %d: %s has no facts file", part.name, n+1, m[2])
			default:
				shownUnasked[m[2]] = true
			}
		}
	}
	for _, part := range u.parts {
		if part.gate && !shownFirst[part.name] {
			add("no later part shows the first answers: {{first %s}}", part.name)
		}
		if part.facts != "" && !shownUnasked[part.name] {
			add("no later part shows what was not asked: {{not asked %s}}", part.name)
		}
	}
	if gates == 0 || gates > gatesMax {
		add("a unit has 1 to %d gates, this one has %d", gatesMax, gates)
	}
	problems = append(problems, checkFiles(u)...)
	return append(problems, checkAuthor(u)...), nil
}

// checkText looks for what makes any text here hard to read or wrong.
func checkText(file, text string) []string {
	var problems []string
	for n, line := range strings.Split(text, "\n") {
		if strings.ContainsRune(line, '\u2014') {
			problems = append(problems, fmt.Sprintf("line %d has an em-dash", n+1))
		}
		if utf8.RuneCountInString(line) > widthMax && !strings.Contains(line, "](") && !strings.Contains(line, "://") {
			problems = append(problems, fmt.Sprintf("line %d is wider than %d characters", n+1, widthMax))
		}
		for _, m := range fileLink.FindAllStringSubmatch(line, -1) {
			if strings.Contains(m[1], ":") {
				continue
			}
			if _, err := os.Stat(filepath.Join(filepath.Dir(file), filepath.FromSlash(m[1]))); err != nil {
				problems = append(problems, fmt.Sprintf("line %d links to %s, which is not there", n+1, m[1]))
			}
		}
	}
	return problems
}

func checkQuestions(questions []question, text string) []string {
	var problems []string
	if len(questions) == 0 {
		return []string{"has no question, a line that starts with ##"}
	}
	seen := map[string]bool{}
	for _, q := range questions {
		if seen[strings.ToLower(q.heading)] {
			problems = append(problems, fmt.Sprintf("has the question %q twice", q.heading))
		}
		seen[strings.ToLower(q.heading)] = true
		if q.max == 0 && written(own(q.body, q.help)) {
			problems = append(problems, fmt.Sprintf("%q is answered as shipped. Help lines start with >", q.heading))
		}
		if len(ticked(q, q.body)) > 0 {
			problems = append(problems, fmt.Sprintf("%q has a ticked box as shipped", q.heading))
		}
		if q.max > 0 && (q.min < 1 || q.min > q.max || q.max >= len(q.options)) {
			problems = append(problems, fmt.Sprintf("%q: pick %d to %d does not fit %s", q.heading, q.min, q.max, count(len(q.options), "box")))
		}
	}
	for _, c := range comment.FindAllString(text, -1) {
		if !knownRules.MatchString(c) {
			problems = append(problems, fmt.Sprintf("does not know the comment %s", c))
		}
	}
	return problems
}

// checkFacts compares the boxes of a gate with its facts file.
func checkFacts(part part, questions []question) []string {
	if part.facts == "" {
		return nil
	}
	text, err := readText(part.facts)
	if err != nil {
		return []string{err.Error()}
	}
	problems := checkText(part.facts, text)
	var options, headings []string
	for _, q := range questions {
		options = append(options, q.options...)
	}
	for _, f := range parseGate(text) {
		headings = append(headings, f.heading)
		if !written(f.body) {
			problems = append(problems, fmt.Sprintf("the facts for %q are empty", f.heading))
		}
	}
	if !slices.Equal(options, headings) {
		problems = append(problems, fmt.Sprintf("the boxes are %q and the facts are %q", options, headings))
	}
	return problems
}

// checkFiles looks at what a unit has besides its texts.
func checkFiles(u *unit) []string {
	tools, err := kit.Tools(u.dir)
	if err != nil {
		return []string{err.Error()}
	}
	problems := kit.CheckTools(u.dir, tools)
	if kit.HasCheck(u.dir) && !kit.HasWork(u.dir) {
		problems = append(problems, "there is a check, and no practice or build for it to look at")
	}
	return problems
}

var elsewhere = regexp.MustCompile(`(?m)^Also taught in:((?:.+\n?)+)`)

// checkElsewhere looks up the exercises that a text names as "Also taught in:",
// when the other courses are next to this one.
func checkElsewhere(root, text string) []string {
	var problems []string
	course := ""
	for _, m := range elsewhere.FindAllStringSubmatch(text, -1) {
		for _, word := range strings.Fields(m[1]) {
			word = strings.Trim(word, "`,.;()")
			if !strings.Contains(word, "/") {
				switch strings.ToLower(word) {
				case "golings", "typescriptlings", "instinctlings":
					course = word
				}
				continue
			}
			dir := filepath.Join(root, "..", course)
			if _, err := os.Stat(dir); course == "" || err != nil {
				continue
			}
			if strings.ToLower(course) != "instinctlings" {
				dir = filepath.Join(dir, "exercises")
			}
			if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(word))); err != nil {
				problems = append(problems, fmt.Sprintf("%s has no %s", course, word))
			}
		}
	}
	return problems
}

func checkAuthor(u *unit) []string {
	text, err := readText(filepath.Join(u.dir, authorFile))
	if err != nil {
		return []string{"has no " + authorFile}
	}
	var problems []string
	questions := make([]question, len(authorParts))
	for i, h := range authorParts {
		questions[i].heading = h
	}
	found := sections(questions, text)
	for _, h := range authorParts {
		if !written(own(found[h], "")) {
			problems = append(problems, fmt.Sprintf("%s: nothing under \"## %s\"", authorFile, h))
		}
	}
	if _, ok := findDate(found[authorParts[len(authorParts)-1]]); !ok {
		problems = append(problems, authorFile+": no date on which the sources were checked, written as 2027-03-01")
	}
	for _, problem := range checkText(filepath.Join(u.dir, authorFile), text) {
		problems = append(problems, authorFile+": "+problem)
	}
	return problems
}

// walk goes through a unit as three learners, each in a throwaway journal:
// one who writes nothing, one who writes a word, and one who skips.
func walk(root string, u *unit, now time.Time) ([]string, error) {
	var problems []string
	for _, skip := range []bool{false, true} {
		dir, err := os.MkdirTemp("", "verify-")
		if err != nil {
			return nil, err
		}
		found, err := walkOnce(root, dir, u, skip, now)
		if err = errors.Join(err, os.RemoveAll(dir)); err != nil {
			return nil, err
		}
		problems = append(problems, found...)
	}
	return problems, nil
}

func walkOnce(root, dir string, u *unit, skip bool, now time.Time) ([]string, error) {
	journal, err := openJournal(dir)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	p := &player{root: root, units: []*unit{u}, journal: journal, work: filepath.Join(dir, workDir), in: bufio.NewReader(&out), out: &out, now: now}
	if err := p.next(u, false); err != nil {
		return nil, err
	}
	for journal.position(u) < len(u.parts) {
		at := journal.position(u)
		gate := u.parts[at]
		if !gate.gate { // it waits for the check, and nobody has done the work here
			if err := p.next(u, true); err != nil {
				return nil, err
			}
			continue
		}
		if !skip {
			if err := p.next(u, false); err != nil {
				return nil, err
			}
			if journal.position(u) != at {
				return []string{gate.name + ".md opens with an empty file"}, nil
			}
			text, err := readText(gate.path)
			if err != nil {
				return nil, err
			}
			filled := shortAnswers(text, nextMonth(p.today()))
			if err := os.WriteFile(journal.answerFile(u.id, gate.name), []byte(filled), 0o644); err != nil {
				return nil, err
			}
		}
		out.Reset()
		if err := p.next(u, skip); err != nil {
			return nil, err
		}
		if journal.position(u) == at {
			return []string{gate.name + ".md does not open with short answers: " + strings.TrimSpace(out.String())}, nil
		}
	}
	return nil, nil
}

// shortAnswers fills in a gate with as little as a learner could.
func shortAnswers(text, date string) string {
	var b strings.Builder
	head, _, _ := strings.Cut("\n"+text, "\n## ")
	b.WriteString(head)
	for _, q := range parseGate(text) {
		body, answer := q.body, "x"
		for _, o := range q.options[:min(q.min, len(q.options))] {
			body = strings.Replace(body, "[ ] "+o, "[x] "+o, 1)
		}
		if q.date {
			answer = date
		}
		fmt.Fprintf(&b, "\n## %s\n%s\n%s\n", q.heading, body, answer)
	}
	return b.String()
}

func checkDrills(root string, units []*unit) (string, []string) {
	drills, err := loadDrills(root)
	if err != nil {
		return drillDir, []string{err.Error()}
	}
	var problems []string
	nothing, sure := 0, 0
	for _, d := range drills {
		if d.nothing {
			nothing++
		}
		if d.kind == "sure" {
			sure++
		}
		if d.afterUnit != "" && !slices.ContainsFunc(units, func(u *unit) bool { return u.id == d.afterUnit }) {
			problems = append(problems, fmt.Sprintf("%s: there is no %s", d.id, d.afterUnit))
		}
		text, err := readText(filepath.Join(root, drillDir, d.id+".md"))
		if err != nil {
			return drillDir, []string{err.Error()}
		}
		for _, problem := range checkText(filepath.Join(root, drillDir, d.id+".md"), text) {
			problems = append(problems, d.id+": "+problem)
		}
	}
	if len(drills) >= 2*nothingEvery && nothing*nothingEvery < len(drills) {
		problems = append(problems, fmt.Sprintf("only %d of %d have nothing wrong. At least a quarter should", nothing, len(drills)))
	}
	if len(drills) >= 2*nothingEvery && sure > 0 && sure < sureMin {
		problems = append(problems, fmt.Sprintf("only %d are of the kind sure. The table of confidence needs %d", sure, sureMin))
	}
	return fmt.Sprintf("%s, %d of %d with nothing wrong", drillDir, nothing, len(drills)), problems
}
