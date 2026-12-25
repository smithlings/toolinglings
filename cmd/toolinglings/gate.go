package main

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

var (
	comment    = regexp.MustCompile(`(?s)<!--.*?-->`)
	pickRule   = regexp.MustCompile(`<!--\s*pick (\d+) to (\d+)\s*-->`)
	dateRule   = regexp.MustCompile(`<!--\s*date( or words)?\s*-->`)
	knownRules = regexp.MustCompile(`^<!--\s*(pick \d+ to \d+|date( or words)?)\s*-->$`)
	box        = regexp.MustCompile(`^\s*[-*+]\s*\[\s*([xX]?)\s*\]\s*(.+?)\s*$`)
	dateText   = regexp.MustCompile(`\b\d{4}-\d{2}-\d{2}\b`)
)

// question is one "## " heading of a gate.
type question struct {
	heading  string
	body     string
	help     string   // the words of the author's lines, which start with >
	min, max int      // boxes to tick, 0 and 0 for none
	options  []string // the boxes
	date     bool
	words    bool // words will do instead of a date
}

func parseGate(text string) []question {
	var questions []question
	for line := range strings.Lines(text) {
		if h, ok := strings.CutPrefix(line, "## "); ok {
			questions = append(questions, question{heading: strings.TrimSpace(h)})
		} else if n := len(questions); n > 0 {
			questions[n-1].body += line
		}
	}
	for i := range questions {
		q := &questions[i]
		if m := pickRule.FindStringSubmatch(q.body); m != nil {
			q.min, _ = strconv.Atoi(m[1])
			q.max, _ = strconv.Atoi(m[2])
		}
		for line := range strings.Lines(q.body) {
			if text, ok := quoted(line); ok {
				q.help = strings.TrimSpace(q.help + " " + text)
			}
			if m := box.FindStringSubmatch(line); m != nil && q.max > 0 {
				q.options = append(q.options, strings.TrimSpace(m[2]))
			}
		}
		if m := dateRule.FindStringSubmatch(q.body); m != nil {
			q.date, q.words = true, m[1] != ""
		}
	}
	return questions
}

// sections cuts a learner's file at the headings of the given questions. A
// heading that the learner added stays part of the answer above it.
func sections(questions []question, text string) map[string]string {
	found, current := map[string]string{}, ""
	for line := range strings.Lines(text) {
		if h, ok := strings.CutPrefix(line, "##"); ok {
			i := slices.IndexFunc(questions, func(q question) bool { return strings.EqualFold(q.heading, strings.TrimSpace(h)) })
			if i >= 0 {
				current = questions[i].heading
				found[current] += ""
				continue
			}
		}
		if current != "" {
			found[current] += line
		}
	}
	return found
}

// quoted returns the words of a line that starts with >.
func quoted(line string) (string, bool) {
	line = strings.TrimSpace(line)
	return strings.Join(strings.Fields(strings.Trim(line, "> ")), " "), strings.HasPrefix(line, ">")
}

// own returns what the learner wrote: no comments, and none of the author's
// lines. A line with > that the author did not write is the learner's.
func own(body, help string) string {
	var b strings.Builder
	for line := range strings.Lines(comment.ReplaceAllString(body, "")) {
		if text, ok := quoted(line); !ok || !strings.Contains(help, text) {
			b.WriteString(line)
		}
	}
	return strings.TrimSpace(b.String())
}

func written(answer string) bool {
	return strings.ContainsFunc(answer, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) })
}

// ticked returns the options of q that are ticked in body.
func ticked(q question, body string) []string {
	var picks []string
	for line := range strings.Lines(body) {
		m := box.FindStringSubmatch(line)
		if m == nil || m[1] == "" {
			continue
		}
		for _, o := range q.options {
			if strings.HasPrefix(strings.ToLower(strings.TrimSpace(m[2])), strings.ToLower(o)) && !slices.Contains(picks, o) {
				picks = append(picks, o)
			}
		}
	}
	return picks
}

// findDate returns the first real date in text.
func findDate(text string) (string, bool) {
	for _, s := range dateText.FindAllString(text, -1) {
		if _, err := time.Parse(time.DateOnly, s); err == nil {
			return s, true
		}
	}
	return "", false
}

// result is what a filled-in gate says.
type result struct {
	problems []string
	empty    bool // the learner has written and ticked nothing at all
	picks    []string
	date     string
	undated  bool // there is a question for a date and no date to come
}

// check compares the learner's text with the questions they were given.
// today is a date such as 2027-03-01.
func check(questions []question, text, today string) result {
	r := result{empty: true}
	problem := func(q question, format string, args ...any) {
		r.problems = append(r.problems, fmt.Sprintf("%q ", q.heading)+fmt.Sprintf(format, args...))
	}
	found := sections(questions, text)
	for _, q := range questions {
		body, ok := found[q.heading]
		answer := own(body, q.help)
		if (q.max == 0 && written(answer)) || len(ticked(q, body)) > 0 {
			r.empty = false
		}
		switch {
		case !ok:
			problem(q, "is not in your file any more. Please put the line \"## %s\" back.", q.heading)
		case q.max > 0:
			picks := ticked(q, body)
			if len(picks) < q.min || len(picks) > q.max {
				problem(q, "needs %s ticked, as in [x]. You have %d.", span(q.min, q.max), len(picks))
			}
			r.picks = append(r.picks, picks...)
		case answer != "" && !written(answer):
			problem(q, "has no word in it yet.")
		case !written(answer):
			problem(q, "has no answer yet.")
		case q.date:
			date, ok := findDate(answer)
			switch {
			case ok && date > today:
				r.date = date
			case ok:
				problem(q, "needs a date after today. You wrote %s.", date)
			case !q.words:
				problem(q, "needs a date, written like this: %s.", nextMonth(today))
			}
		}
	}
	r.undated = r.date == "" && slices.ContainsFunc(questions, func(q question) bool { return q.date })
	return r
}

func span(min, max int) string {
	if min == max {
		return count(min, "box")
	}
	return fmt.Sprintf("%d to %s", min, count(max, "box"))
}

func nextMonth(today string) string {
	t, _ := time.Parse(time.DateOnly, today)
	return t.AddDate(0, 0, 30).Format(time.DateOnly)
}

func count(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	if strings.HasSuffix(word, "x") {
		return fmt.Sprintf("%d %ses", n, word)
	}
	return fmt.Sprintf("%d %ss", n, word)
}
