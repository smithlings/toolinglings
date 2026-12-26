package main

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

var day = time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC)

const (
	gateOne = "# Gate one\n\nIntro.\n\n## What do you know?\n\n> Our help.\n\n## Which area?\n\n<!-- pick 1 to 2 -->\n\n- [ ] people\n- [ ] data\n- [ ] time\n"
	gateTwo = "# Gate two\n\n## Your decision\n\n> Our help.\n\n## Look again on\n\n<!-- date -->\n"
)

// bakery is a small course of two units and three drills.
func bakery(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for file, text := range map[string]string{
		"units/01_bread/01_request.md":        "# Too much bread\n\nWe throw bread away.\n",
		"units/01_bread/02_gate_one.md":       gateOne,
		"units/01_bread/02_gate_one.facts.md": "## people\n\nTen regulars.\n\n## data\n\nMondays are worst.\n\n## time\n\nSince May.\n",
		"units/01_bread/03_middle.md":         "# Middle\n\nSECRET OF THE MIDDLE\n",
		"units/01_bread/04_gate_two.md":       gateTwo,
		"units/01_bread/05_end.md":            "# End\n\n{{not asked 02_gate_one}}\n{{first 02_gate_one}}\n{{first 04_gate_two}}\n",
		"units/01_bread/AUTHOR.md":            author,
		"units/02_oven/01_look.md":            "# The oven\n\nLook at code.\n",
		"units/02_oven/02_gate_guess.md":      "# Guess\n\n## How hot?\n\n> A number.\n",
		"units/02_oven/03_end.md":             "# Was it?\n\n{{first 02_gate_guess}}\n",
		"units/02_oven/AUTHOR.md":             author,
		"units/02_oven/practice/oven.txt":     "200\n",
		"decisions/look_back.md":              "# Look back\n\n## What happened?\n\n## Is it over?\n\n<!-- date or words -->\n",
		"drills/01_ask.md":                    "# Flour\n- kind: choose\n- answers: decide / find out\n- right: decide\n- nothing wrong: yes\n---\nFlour?\n---\nBECAUSE FLOUR\n",
		"drills/02_sure.md":                   "# Salt\n- kind: sure\n- answers: yes / no\n- right: no\n---\nSalt?\n---\nBECAUSE SALT\n",
		"drills/03_later.md":                  "# Yeast\n- kind: open\n- after: 14 days from units/01_bread\n---\nYeast?\n---\nBECAUSE YEAST\n",
	} {
		put(t, filepath.Join(root, filepath.FromSlash(file)), text)
	}
	return root
}

const author = "# For authors\n\n## What the learner asks next time\n\nWho eats it?\n\n## When the tool is not worth it\n\nNever.\n\n## What the check accepts and refuses\n\nNo check.\n\n## What was tried, and what was not\n\nAll.\n\n## What is invented\n\nAll.\n\n## Sources and when they were checked\n\nNone needed, 2027-01-05.\n"

func put(t *testing.T, file, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func get(t *testing.T, file string) string {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// do runs one command with typed input and returns what it printed.
func do(t *testing.T, root string, now time.Time, typed string, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	if err := run(args, root, strings.NewReader(typed), &out, now); err != nil {
		t.Fatalf("%v: %v\n%s", args, err, out.String())
	}
	return out.String()
}

func contains(t *testing.T, got string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}

func lacks(t *testing.T, got string, unwanted ...string) {
	t.Helper()
	for _, s := range unwanted {
		if strings.Contains(got, s) {
			t.Errorf("should not show %q in:\n%s", s, got)
		}
	}
}

func mine(root, gate string) string {
	return filepath.Join(root, "journal", "units", "01_bread", gate+".md")
}

var filledOne = strings.NewReplacer("> Our help.\n", "> Our help.\n\nI know the baker.\n", "[ ] data", "[x] data").Replace(gateOne)

func TestGateHoldsTheNextPartBack(t *testing.T) {
	root := bakery(t)
	contains(t, do(t, root, day, "", "next", "bread"), "We throw bread away.", "What do you know?", "journal/units/01_bread/02_gate_one.md")
	out := do(t, root, day, "", "next")
	contains(t, out, "There is nothing in the file yet")
	lacks(t, out, "SECRET")
	put(t, mine(root, "02_gate_one"), strings.ReplaceAll(gateOne, "[ ]", "[x]"))
	contains(t, do(t, root, day, "", "next"), `"What do you know?" has no answer yet`, "1 to 2 boxes ticked")

	put(t, mine(root, "02_gate_one"), filledOne)
	out = do(t, root, day, "", "next")
	contains(t, out, "You asked about: data", "Mondays are worst.", "SECRET", "Your decision")
	lacks(t, out, "Ten regulars.", "Since May.")
}

func TestStartAsksAndGoesBack(t *testing.T) {
	root := bakery(t)
	// On, an empty gate, words instead of a key, back, on to the gate, stop.
	out := do(t, root, day, "\n\nI know the baker\nback\n\nstop\n", "start")
	contains(t, out, "nothing in the file yet", "Please write your answers in the file", "Stopped.")
	if n := strings.Count(out, "We throw bread away."); n != 2 {
		t.Errorf("the request was shown %d times, want 2", n)
	}
	lacks(t, out, "SECRET")
	contains(t, do(t, root, day, "", "list"), "part 2 of 5")

	put(t, mine(root, "02_gate_one"), filledOne)
	// The place is kept. The input ends after two keys, which also stops.
	out = do(t, root, day, "\n\n", "start")
	lacks(t, out, "We throw bread away.")
	contains(t, out, "Mondays are worst.", "SECRET", "Your decision", "Stopped.")
	// Back to a gate shows its facts again.
	contains(t, do(t, root, day, "back\nback\nstop\n", "start"), "You have been here already", "Mondays are worst.")
}

func TestWorkComesBeforeTheAnswers(t *testing.T) {
	setup := func() string {
		root := bakery(t)
		put(t, filepath.Join(root, "units", "02_oven", "01_look.md"), "# The oven\n\nThen: go run ./cmd/toolinglings check 02_oven\n")
		put(t, filepath.Join(root, "units", "02_oven", "check", "main.go"), "package main\n")
		return root
	}
	root := setup()
	// Enter does not lead to the next part, a word that nobody knows neither.
	out := do(t, root, day, "\nanswers\nstop\n", "start", "oven")
	contains(t, out, "the check is content", "The check has not been content yet", "check 02_oven")
	lacks(t, out, "How hot?")
	out = do(t, root, day, "", "next", "oven")
	contains(t, out, "The check has not been content yet")
	lacks(t, out, "How hot?")

	contains(t, do(t, root, day, "skip\nstop\n", "start", "oven"), "How hot?")
	do(t, root, day, "", "skip", "oven")
	contains(t, do(t, root, day, "", "list"), "read 2027-03-01, check open")

	root = setup()
	do(t, root, day, "", "next", "oven")
	contains(t, do(t, root, day, "", "skip", "oven"), "How hot?")

	root = setup()
	j, err := openJournal(filepath.Join(root, "journal"))
	if err != nil {
		t.Fatal(err)
	}
	if err := j.update(func(s *state) { s.unit("units/02_oven").Checked = "2027-03-01" }); err != nil {
		t.Fatal(err)
	}
	out = do(t, root, day, "\nstop\n", "start", "oven")
	contains(t, out, "How hot?")
	lacks(t, out, "the check is content")
	do(t, root, day, "", "skip", "oven")
	contains(t, do(t, root, day, "", "list"), "finished 2027-03-01")
}

func TestSkipIsWrittenDown(t *testing.T) {
	root := bakery(t)
	do(t, root, day, "", "next", "bread")
	out := do(t, root, day, "", "skip")
	contains(t, out, "Noted", "SECRET")
	out = do(t, root, day, "skip\n\n", "start")
	contains(t, out, "Ten regulars.", "Mondays are worst.", "Since May.", "without all the answers", "(nothing)")
	contains(t, do(t, root, day, "", "list"), "finished 2027-03-01, 2 skipped")
	contains(t, do(t, root, day, "", "due"), "No decision is waiting")
}

func TestSkipWithAllAnswersIsNoSkip(t *testing.T) {
	root := bakery(t)
	do(t, root, day, "", "next", "bread")
	put(t, mine(root, "02_gate_one"), filledOne)
	out := do(t, root, day, "", "skip")
	lacks(t, out, "Noted")
	contains(t, out, "Mondays are worst.")
}

func finish(t *testing.T, root string) string {
	t.Helper()
	do(t, root, day, "", "next", "bread")
	put(t, mine(root, "02_gate_one"), filledOne)
	do(t, root, day, "", "next")
	put(t, mine(root, "04_gate_two"), strings.Replace(gateTwo, "> Our help.\n", "Bake less.\n", 1)+"\n2027-04-01\n")
	return do(t, root, day, "", "next")
}

func TestFirstAnswersAreKept(t *testing.T) {
	root := bakery(t)
	out := finish(t, root)
	contains(t, out, "| I know the baker.", "| data", "| Bake less.", "people (you did not ask)", "time (you did not ask)", "last part")
	lacks(t, out, "data (you did not ask)", "| people", "Our help")

	put(t, mine(root, "02_gate_one"), strings.Replace(filledOne, "the baker", "everything", 1))
	out = do(t, root, day, "\n\n\n\n\n", "start", "bread")
	contains(t, out, "You finished this one on 2027-03-01", "| I know the baker.", "You changed this later")
}

func TestAuthorsChangesNeverTouchTheLearnersWords(t *testing.T) {
	root := bakery(t)
	shipped := filepath.Join(root, "units", "01_bread", "02_gate_one.md")
	do(t, root, day, "", "next", "bread")
	newer := strings.Replace(gateOne, "What do you know?", "What do you know, and from whom?", 1)

	put(t, shipped, newer)
	contains(t, do(t, root, day, "stop\n", "start"), "delete your file")
	if got := get(t, mine(root, "02_gate_one")); got != gateOne {
		t.Errorf("the learner's file was replaced:\n%s", got)
	}
	if err := os.Remove(mine(root, "02_gate_one")); err != nil {
		t.Fatal(err)
	}
	do(t, root, day, "stop\n", "start")
	if got := get(t, mine(root, "02_gate_one")); got != newer {
		t.Errorf("want the new questions, got:\n%s", got)
	}

	put(t, shipped, gateOne)
	words := strings.Replace(filledOne, "What do you know?", "What do you know, and from whom?", 1)
	put(t, mine(root, "02_gate_one"), words)
	contains(t, do(t, root, day, "stop\n", "start"), "have a newer version")
	// An added part before the learner's place does not move them.
	put(t, filepath.Join(root, "units", "01_bread", "00_hello.md"), "# Hello\n")
	contains(t, do(t, root, day, "", "next"), "SECRET")
	if got := get(t, mine(root, "02_gate_one")); got != words {
		t.Errorf("the learner's file was changed:\n%s", got)
	}
}

func TestDeletedStateKeepsTheTexts(t *testing.T) {
	root := bakery(t)
	finish(t, root)
	if err := os.RemoveAll(filepath.Join(root, "journal", ".state")); err != nil {
		t.Fatal(err)
	}
	contains(t, do(t, root, day, "", "next", "bread"), "part 2 of 5")
	contains(t, do(t, root, day, "", "next"), "SECRET")
	if got := get(t, mine(root, "02_gate_one")); got != filledOne {
		t.Errorf("the learner's file was changed:\n%s", got)
	}
}

func TestBrokenStateIsNotOverwritten(t *testing.T) {
	root := bakery(t)
	file := filepath.Join(root, "journal", ".state", "progress.json")
	put(t, file, "{half")
	if err := run([]string{"start"}, root, strings.NewReader(""), &bytes.Buffer{}, day); err == nil {
		t.Error("want an error")
	}
	if got := get(t, file); got != "{half" {
		t.Errorf("the file was changed to %q", got)
	}
}

func TestPracticeIsCopiedOnce(t *testing.T) {
	root := bakery(t)
	contains(t, do(t, root, day, "", "next", "oven"), "Your files for this unit are in")
	copied := filepath.Join(root, "work", "02_oven", "oven.txt")
	if got := get(t, copied); got != "200\n" {
		t.Fatalf("got %q", got)
	}
	put(t, copied, "my own\n")
	do(t, root, day, "", "next", "oven")
	if got := get(t, copied); got != "my own\n" {
		t.Errorf("the learner's copy was changed to %q", got)
	}
}

func TestDecisionsComeDue(t *testing.T) {
	root := bakery(t)
	finish(t, root)
	contains(t, do(t, root, day, "", "due"), "2027-04-01  not yet")
	later := day.AddDate(0, 1, 0)
	contains(t, do(t, root, later, "", "list"), "decisions: 1 to look at again")
	contains(t, do(t, root, later, "", "due"), "now", "| Bake less.", "journal/decisions/2027-04-01_01_bread.md")
	contains(t, do(t, root, later, "", "due"), "has no answer yet")

	file := filepath.Join(root, "journal", "decisions", "2027-04-01_01_bread.md")
	put(t, file, "## What happened?\nLess waste.\n## Is it over?\nNo, 2027-06-01\n")
	contains(t, do(t, root, later, "", "due"), "It comes back on 2027-06-01")
	contains(t, do(t, root, later, "", "due"), "2027-06-01  not yet")

	june := day.AddDate(0, 3, 0)
	do(t, root, june, "", "due")
	put(t, filepath.Join(root, "journal", "decisions", "2027-06-01_01_bread.md"), "## What happened?\nFine.\n## Is it over?\nYes\n")
	contains(t, do(t, root, june, "", "due"), "looked at. Your notes")
	contains(t, do(t, root, june, "", "due"), "No decision is waiting")
}

func TestDatesCanBeChangedAndAdded(t *testing.T) {
	root := bakery(t)
	finish(t, root)
	file := mine(root, "04_gate_two")
	put(t, file, strings.Replace(get(t, file), "2027-04-01", "2027-05-05", 1))
	contains(t, do(t, root, day, "", "due"), "2027-05-05  not yet")
	for _, gone := range []string{"5 May 2027", ""} {
		put(t, file, regexp.MustCompile(`\n(2027-05-05|5 May 2027)\n`).ReplaceAllString(get(t, file), "\n"+gone+"\n"))
		contains(t, do(t, root, day, "", "due"), "2027-05-05  not yet", "no date that I can read. So 2027-05-05 stays")
	}

	root = bakery(t)
	do(t, root, day, "", "next", "bread")
	do(t, root, day, "", "skip")
	contains(t, do(t, root, day, "", "skip"), "I will not remind you", "2027-03-31")
	out := do(t, root, day, "", "due")
	contains(t, out, "No decision is waiting")
	lacks(t, out, "read")
	put(t, mine(root, "04_gate_two"), strings.Replace(gateTwo, "<!-- date -->", "6 June 2027", 1))
	contains(t, do(t, root, day, "", "due"), "I cannot read the date. Please write it like 2027-03-31")
	put(t, mine(root, "04_gate_two"), strings.Replace(gateTwo, "<!-- date -->", "2027-06-06", 1))
	contains(t, do(t, root, day, "", "due"), "2027-06-06  not yet")
}

func TestUTF16(t *testing.T) {
	file := filepath.Join(t.TempDir(), "gate.md")
	put(t, file, "\xff\xfe#\x00 \x00\xe4\x00\r\x00\n\x00")
	if got, err := readText(file); err != nil || got != "# \u00e4\n" {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestVerifyCountsSureDrills(t *testing.T) {
	root := bakery(t)
	for _, n := range []string{"4", "5", "6", "7", "8"} {
		put(t, filepath.Join(root, "drills", "0"+n+"_x.md"), "# X\n- kind: open\n- nothing wrong: yes\n---\nX?\n---\nY\n")
	}
	var out bytes.Buffer
	if err := run([]string{"verify"}, root, nil, &out, day); err == nil {
		t.Error("want an error")
	}
	contains(t, out.String(), "only 1 are of the kind sure")
}

func TestCheck(t *testing.T) {
	questions := parseGate(gateOne + "\n" + gateTwo)
	full := filledOne + "\n" + strings.Replace(gateTwo, "> Our help.\n", "Bake less.\n", 1) + "\n2027-04-01\n"
	for _, tt := range []struct {
		name, old, new string
		problem        string
	}{
		{"filled", "", "", ""},
		{"one word", "I know the baker.", "x", ""},
		{"other alphabets", "I know the baker.", "パン", ""},
		{"windows line ends", "\n", "\r\n", ""},
		{"only signs", "I know the baker.", "- ?", "no word in it"},
		{"behind a >", "I know the baker.", "> I know the baker.", ""},
		{"in the help line", "> Our help.\n\nI know the baker.", "> Our help. The baker knows.", ""},
		{"help wrapped by an editor", "> Our help.\n\nI know the baker.", "> Our\n> help.", "no answer yet"},
		{"only a picture", "I know the baker.", "\U0001F35E", "no word in it"},
		{"only a comment", "I know the baker.", "<!-- I know -->", "no answer yet"},
		{"big X", "[x] data", "[X] data", ""},
		{"no space in the box", "- [ ] time", "- [x]time", ""},
		{"a word after the box", "[x] data", "[x] data, all of it", ""},
		{"no box", "[x] data", "[ ] data", "You have 0"},
		{"too many boxes", "- [ ]", "- [x]", "You have 3"},
		{"heading gone", "## Which area?", "Which area?", "put the line"},
		{"own heading in an answer", "I know the baker.", "## My list\nthe baker", ""},
		{"day has passed", "2027-04-01", "2027-02-01", "after today"},
		{"today", "2027-04-01", "2027-03-01", "after today"},
		{"no such day", "2027-04-01", "2027-02-30", "needs a date"},
		{"words for a date", "2027-04-01", "next month", "written like this: 2027-03-31"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "gate.md")
			put(t, file, strings.ReplaceAll(full, tt.old, tt.new))
			if tt.old == "" {
				put(t, file, full)
			}
			text, err := readText(file)
			if err != nil {
				t.Fatal(err)
			}
			got := strings.Join(check(questions, text, "2027-03-01").problems, "\n")
			if (got == "") != (tt.problem == "") || !strings.Contains(got, tt.problem) {
				t.Errorf("got %q, want %q", got, tt.problem)
			}
		})
	}
}

func TestDrills(t *testing.T) {
	root := bakery(t)
	answer := func(now time.Time, flour, salt string) string {
		// The order is random, so the same answers must fit both: an answer
		// that does not fit is asked again.
		return do(t, root, now, flour+"\n"+salt+"\nwhy not\n80\n"+flour+"\n"+salt+"\nwhy not\n80\n", "drill")
	}
	out := answer(day, "find", "yes")
	contains(t, out, "BECAUSE FLOUR", "BECAUSE SALT", "We say: decide. You said: find out.", "2 will come back soon", "You have 1.")
	contains(t, do(t, root, day, "", "drill"), "1 more drill will open")
	lacks(t, out, "Yeast")
	contains(t, do(t, root, day, "", "drill"), "No drill for today", "2027-03-02")

	next := day.AddDate(0, 0, 1)
	contains(t, answer(next, "d", "n"), "We say so too: decide.", "We say so too: no.")
	contains(t, do(t, root, next, "", "drill"), "No drill for today", "2027-03-05")
	contains(t, do(t, root, next.AddDate(0, 0, 3), "stop\n", "drill"), "2 drills", "nothing was noted")
}

func TestDrillWaitsForItsCase(t *testing.T) {
	root := bakery(t)
	finish(t, root)
	for _, name := range []string{"01_ask.md", "02_sure.md"} {
		if err := os.Remove(filepath.Join(root, "drills", name)); err != nil {
			t.Fatal(err)
		}
	}
	contains(t, do(t, root, day, "", "drill"), "2027-03-15")
	contains(t, do(t, root, day.AddDate(0, 0, 14), "more time\npartly\n", "drill"), "You wrote: more time", "BECAUSE YEAST", "1 will come back")
}

func TestMissedDrillsComeFirst(t *testing.T) {
	root := bakery(t)
	put(t, filepath.Join(root, "journal", ".state", "progress.json"),
		`{"units":{},"drills":{"01_ask":{"streak":2,"next":"2027-02-01"},"02_sure":{"streak":0,"next":"2027-02-01"}}}`)
	put(t, filepath.Join(root, "drills", "04_new.md"), "# Milk\n- kind: open\n---\nMilk?\n---\nBECAUSE MILK\n")
	units, err := loadUnits(root)
	if err != nil {
		t.Fatal(err)
	}
	j, err := openJournal(filepath.Join(root, "journal"))
	if err != nil {
		t.Fatal(err)
	}
	pool, _, _, err := (&player{root: root, units: units, journal: j, now: day}).drillPool()
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, d := range pool {
		ids = append(ids, d.id)
	}
	if want := []string{"02_sure", "04_new", "01_ask"}; !slices.Equal(ids, want) {
		t.Errorf("got %q, want %q", ids, want)
	}
}

func TestConfidence(t *testing.T) {
	var out bytes.Buffer
	p := &player{journal: &journal{}, out: &out}
	for i := range 20 {
		p.journal.state.Sure = append(p.journal.state.Sure, sureAnswer{Percent: 50 + 45*(i%2), Right: i%4 == 1})
	}
	p.confidence()
	contains(t, out.String(), "50 to 69 percent sure: right 0 of 10", "90 to 100 percent sure: right 5 of 10")
}

func TestNames(t *testing.T) {
	root := bakery(t)
	for _, args := range [][]string{{"start", "cake"}, {"start", "_"}, {"dance"}, {"list", "bread"}, {"start", "a", "b"}} {
		if err := run(args, root, strings.NewReader(""), &bytes.Buffer{}, day); err == nil {
			t.Errorf("%q: want an error", args)
		}
	}
	if err := run([]string{"list"}, t.TempDir(), strings.NewReader(""), &bytes.Buffer{}, day); err == nil {
		t.Error("no units: want an error")
	}
}

func TestVerify(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"verify"}, bakery(t), nil, &out, day); err != nil {
		t.Fatalf("the good course fails: %v\n%s", err, out.String())
	}
	gate, facts, end := "units/01_bread/02_gate_one.md", "units/01_bread/02_gate_one.facts.md", "units/01_bread/05_end.md"
	for _, tt := range []struct {
		name, file, old, new, want string
	}{
		{"unknown file", "units/01_bread/notes.txt", "", "x", "does not know this file"},
		{"facts without a part", "units/01_bread/09_x.facts.md", "", "x", "no part with this name"},
		{"answered as shipped", gate, "> Our help.", "Our help.", "answered as shipped"},
		{"ticked as shipped", gate, "[ ] data", "[x] data", "ticked box as shipped"},
		{"no question", gate, "## ", "### ", "has no question"},
		{"same question twice", gate, "Which area?", "What do you know?", "twice"},
		{"pick more than there is", gate, "1 to 2", "1 to 3", "does not fit"},
		{"unknown comment", gate, "pick 1 to 2", "choose 1", "does not know the comment"},
		{"box without a fact", facts, "## time", "## money", "the boxes are"},
		{"empty fact", facts, "Since May.", "", `facts for "time" are empty`},
		{"first answers not shown", end, "{{first 02_gate_one}}", "", "no later part shows the first answers"},
		{"unasked not shown", end, "{{not asked 02_gate_one}}", "", "what was not asked"},
		{"wrong name in a line", end, "{{first 04_gate_two}}", "{{first 04_gate_tow}}", "not a gate before"},
		{"line in a sentence", end, "{{first 04_gate_two}}", "see {{first 04_gate_two}}", "on a line of its own"},
		{"em-dash", end, "# End", "# End \u2014 really", "em-dash"},
		{"wide line", end, "# End", "# End" + strings.Repeat(" wide", 16), "wider than"},
		{"dead link", end, "# End", "# End\n\n[x](../nothing.md)", "not there"},
		{"no author notes", "units/01_bread/AUTHOR.md", "Who eats it?", "", "What the learner asks next time"},
		{"no date of the check", "units/01_bread/AUTHOR.md", "2027-01-05", "", "no date on which"},
		{"drill answer", "drills/01_ask.md", "right: decide", "right: maybe", "not one of the answers"},
		{"drill case", "drills/03_later.md", "01_bread", "01_cake", "there is no units/01_cake"},
		{"drill setting", "drills/01_ask.md", "- kind", "- sort", "does not know the setting"},
		{"drill parts", "drills/01_ask.md", "\n---\n", "\n", "divided by two lines"},
		{"look back", "decisions/look_back.md", "## ", "", "has no question"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			root := bakery(t)
			file := filepath.Join(root, filepath.FromSlash(tt.file))
			text := tt.new
			if tt.old != "" {
				text = strings.ReplaceAll(get(t, file), tt.old, tt.new)
			}
			put(t, file, text)
			var out bytes.Buffer
			if err := run([]string{"verify"}, root, nil, &out, day); err == nil {
				t.Fatalf("verify finds nothing:\n%s", out.String())
			}
			contains(t, out.String(), tt.want)
			for _, dir := range []string{"journal", "work"} {
				if _, err := os.Stat(filepath.Join(root, dir)); err == nil {
					t.Errorf("verify left a folder %s behind", dir)
				}
			}
		})
	}
}

func TestLongTextsWaitForTheReader(t *testing.T) {
	var out bytes.Buffer
	text := strings.Repeat("a line\nanother line\n\n", 10) + "THE END\n"
	show := func(p *player) string {
		out.Reset()
		word, err := p.paged(func() error { p.say("%s", text); return nil })
		if err != nil {
			t.Fatal(err)
		}
		return word
	}
	p := &player{out: &out, in: bufio.NewReader(strings.NewReader("\n\nskip\n\nback\nstop\n"))}
	if show(p) != "" || strings.Contains(out.String(), "more") {
		t.Errorf("without a terminal nothing waits:\n%s", out.String())
	}
	p.rows, p.cols = 11, 80
	if show(p) != "" || strings.Count(out.String(), "Enter: more") != 4 {
		t.Errorf("want 3 waits, and one more for a word it does not know:\n%s", out.String())
	}
	contains(t, out.String(), "THE END")
	for _, want := range []string{"back", "stop"} {
		if got := show(p); got != want || strings.Contains(out.String(), "THE END") {
			t.Errorf("got %q, want %q:\n%s", got, want, out.String())
		}
	}
}

// The facts of a gate come right before the next part. Both together have to
// wait for the reader.
func TestFactsWaitForTheReader(t *testing.T) {
	root := bakery(t)
	long := strings.Repeat("Mondays are worst.\n\n", 12)
	facts := filepath.Join(root, "units", "01_bread", "02_gate_one.facts.md")
	put(t, facts, strings.Replace(get(t, facts), "Mondays are worst.\n", long, 1))
	do(t, root, day, "", "next", "bread")
	put(t, mine(root, "02_gate_one"), filledOne)

	units, err := loadUnits(root)
	if err != nil {
		t.Fatal(err)
	}
	j, err := openJournal(filepath.Join(root, "journal"))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	p := &player{root: root, units: units, journal: j, in: bufio.NewReader(strings.NewReader(strings.Repeat("\n", 9))), out: &out, now: day, rows: 24, cols: 80}
	if err := p.start(units[0]); err != nil {
		t.Fatal(err)
	}
	for _, screen := range strings.Split(out.String(), " stop") {
		if n := strings.Count(screen, "\n"); n > 24 {
			t.Errorf("%d lines without a stop:\n%s", n, screen)
		}
	}
	contains(t, out.String(), "You asked about: data", "SECRET")
}

func TestPlain(t *testing.T) {
	got := plain("**Two** words, see [the page](https://example.org/a).")
	if got := paragraphs("# A\n\nb\n\nc\n"); len(got) != 2 {
		t.Errorf("a heading was left alone: %q", got)
	}
	if want := "Two words, see the page <https://example.org/a>."; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
