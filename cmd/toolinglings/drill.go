package main

import (
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	drillDir  = "drills"
	drillSize = 5
	// sureMin is how many answers it takes before the table of confidence is
	// shown. Eight say little, but there are not many more drills of that kind.
	// verify checks that there are enough.
	sureMin = 8
)

// waitDays is how long a drill stays away after it was got once, twice, and
// so on. A missed one can come back the next day.
var waitDays = []int{3, 7, 21, 60}

var (
	setting   = regexp.MustCompile(`^- ([a-z ]+): (.+)$`)
	afterRule = regexp.MustCompile(`^(\d+) days from (\S+)$`)
)

type drill struct {
	id, title   string
	kind        string // choose, sure or open
	answers     []string
	right       []string
	nothing     bool // there is no trap in it
	afterDays   int
	afterUnit   string
	question    string
	explanation string
}

type drillRecord struct {
	Streak int    `json:"streak"`
	Next   string `json:"next"`
}

type sureAnswer struct {
	Percent int  `json:"percent"`
	Right   bool `json:"right"`
}

func loadDrills(root string) ([]*drill, error) {
	entries, err := os.ReadDir(filepath.Join(root, drillDir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var drills []*drill
	for _, e := range entries {
		text, err := readText(filepath.Join(root, drillDir, e.Name()))
		if err != nil {
			return nil, err
		}
		d, err := parseDrill(text)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path.Join(drillDir, e.Name()), err)
		}
		d.id = strings.TrimSuffix(e.Name(), ".md")
		drills = append(drills, d)
	}
	return drills, nil
}

func parseDrill(text string) (*drill, error) {
	parts := strings.Split(text, "\n---\n")
	if len(parts) != 3 {
		return nil, fmt.Errorf("needs settings, question and explanation, divided by two lines with ---. It has %s", count(len(parts), "part"))
	}
	d := &drill{title: title(parts[0]), question: strings.TrimSpace(parts[1]), explanation: strings.TrimSpace(parts[2])}
	for line := range strings.Lines(parts[0]) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "# ") {
			continue
		}
		m := setting.FindStringSubmatch(line)
		if m == nil {
			return nil, fmt.Errorf("cannot read the setting %q", line)
		}
		switch m[1] {
		case "kind":
			d.kind = m[2]
		case "answers":
			d.answers = strings.Split(m[2], " / ")
		case "right":
			d.right = strings.Split(m[2], " / ")
		case "nothing wrong":
			d.nothing = m[2] == "yes"
		case "after":
			a := afterRule.FindStringSubmatch(m[2])
			if a == nil {
				return nil, fmt.Errorf("after looks like \"14 days from units/01_name\", not %q", m[2])
			}
			d.afterDays, _ = strconv.Atoi(a[1])
			d.afterUnit = a[2]
		default:
			return nil, fmt.Errorf("does not know the setting %q", m[1])
		}
	}
	return d, d.valid()
}

func (d *drill) valid() error {
	switch {
	case d.title == "" || d.question == "" || d.explanation == "":
		return errors.New("needs a title, a question and an explanation")
	case d.kind == "open":
		if len(d.answers)+len(d.right) > 0 {
			return errors.New("an open drill has no answers to choose from")
		}
		return nil
	case d.kind != "choose" && d.kind != "sure":
		return fmt.Errorf("kind is choose, sure or open, not %q", d.kind)
	case len(d.answers) < 2 || len(d.right) == 0:
		return errors.New("needs two or more answers, and the right one")
	}
	for _, r := range d.right {
		if !slices.Contains(d.answers, r) {
			return fmt.Errorf("the right answer %q is not one of the answers", r)
		}
	}
	return nil
}

// drillPool returns the drills for today in the order they should come:
// missed ones, then new ones, then the others whose day has come. later is
// the next day on which something comes back, or "", and closed is how many
// wait for a case that is not finished.
func (p *player) drillPool() (pool []*drill, closed int, later string, err error) {
	drills, err := loadDrills(p.root)
	if err != nil {
		return nil, 0, "", err
	}
	rand.Shuffle(len(drills), func(i, j int) { drills[i], drills[j] = drills[j], drills[i] })
	rank := map[string]int{}
	for _, d := range drills {
		r := p.journal.state.Drills[d.id]
		open := p.unlocked(d)
		if r != nil {
			open = r.Next
		}
		if open == "" {
			closed++
			continue
		}
		if open > p.today() {
			if later == "" || open < later {
				later = open
			}
			continue
		}
		switch {
		case r == nil:
			rank[d.id] = 1
		case r.Streak > 0:
			rank[d.id] = 2
		}
		pool = append(pool, d)
	}
	slices.SortStableFunc(pool, func(a, b *drill) int { return rank[a.id] - rank[b.id] })
	return pool, closed, later, nil
}

// unlocked is the first day on which a drill can be asked, or "" when the case
// it belongs to is not finished.
func (p *player) unlocked(d *drill) string {
	if d.afterUnit == "" {
		return p.today()
	}
	prog := p.journal.state.Units[d.afterUnit]
	if prog == nil || prog.Finished == "" {
		return ""
	}
	day, err := time.Parse(time.DateOnly, prog.Finished)
	if err != nil {
		return ""
	}
	return day.AddDate(0, 0, d.afterDays).Format(time.DateOnly)
}

func (p *player) drill() error {
	pool, closed, later, err := p.drillPool()
	if err != nil {
		return err
	}
	if len(pool) == 0 {
		p.say("No drill for today.")
		if later != "" {
			p.say("The next one comes on %s.", later)
		}
		if closed > 0 {
			p.say("%s will open some days after you have finished a case or a lab.", count(closed, "more drill"))
		}
		return nil
	}
	pool = pool[:min(len(pool), drillSize)]
	p.say("%s. There may be nothing wrong in a drill. Type stop to end.", count(len(pool), "drill"))
	done, missed := 0, 0
	for i, d := range pool {
		p.say("\n%s\n%d of %d  %s\n\n%s\n", ruler, i+1, len(pool), d.title, d.question)
		got, percent, ok := p.askDrill(d)
		if !ok {
			break
		}
		done++
		if !got {
			missed++
		}
		if err := p.recordDrill(d, got, percent); err != nil {
			return err
		}
		if p.rows > 0 && i < len(pool)-1 {
			fmt.Fprint(p.out, "\nEnter: next drill   stop\n> ")
			if word, ok := p.read(); !ok || isStop(word) {
				break
			}
		}
	}
	if done == 0 {
		p.say("\nNo drill answered, so nothing was noted.")
		return nil
	}
	p.say("\n%s\n%s done.", ruler, count(done, "drill"))
	if missed > 0 {
		p.say("%d will come back soon, from tomorrow on.", missed)
	}
	p.confidence()
	return nil
}

func (p *player) recordDrill(d *drill, got bool, percent int) error {
	return p.journal.update(func(s *state) {
		r := s.Drills[d.id]
		if r == nil {
			r = &drillRecord{}
			s.Drills[d.id] = r
			if percent > 0 { // only a first answer says something about being sure
				s.Sure = append(s.Sure, sureAnswer{Percent: percent, Right: got})
			}
		}
		days := 1
		if got {
			days = waitDays[min(r.Streak, len(waitDays)-1)]
			r.Streak++
		} else {
			r.Streak = 0
		}
		r.Next = p.now.AddDate(0, 0, days).Format(time.DateOnly)
	})
}

// askDrill asks one drill and shows its explanation. ok is false when the
// learner stops.
func (p *player) askDrill(d *drill) (got bool, percent int, ok bool) {
	if d.kind == "open" {
		mine, ok := p.ask("your answer, in one line: ", "Write a few words, or stop.", written)
		if !ok {
			return false, 0, false
		}
		p.say("\nYou wrote: %s\n\n%s\n", mine, plain(d.explanation))
		word, ok := p.ask("did you have it? yes, partly or no: ", "Type yes, partly or no.", func(s string) bool { return match([]string{"yes", "partly", "no"}, s) != "" })
		return match([]string{"yes", "partly", "no"}, word) == "yes", 0, ok
	}
	word, ok := p.ask(strings.Join(d.answers, " / ")+"? ", "Type one of: "+strings.Join(d.answers, ", ")+". The first letters are enough.", func(s string) bool { return match(d.answers, s) != "" })
	if !ok {
		return false, 0, false
	}
	mine := match(d.answers, word)
	why, ok := p.ask("why? ", "A few words are enough. You compare them with the explanation.", written)
	if !ok {
		return false, 0, false
	}
	if d.kind == "sure" {
		sure, ok := p.ask("how sure, 50 to 100 percent? ", "Type a number from 50 (I guess) to 100 (certain).", func(s string) bool { return parsePercent(s) > 0 })
		if !ok {
			return false, 0, false
		}
		percent = parsePercent(sure)
	}
	got = slices.Contains(d.right, mine)
	if got {
		p.say("\nWe say so too: %s.", mine)
	} else {
		p.say("\nWe say: %s. You said: %s.", strings.Join(d.right, " or "), mine)
	}
	p.say("Your reason: %s\n\n%s", why, plain(d.explanation))
	return got, percent, true
}

// ask repeats a question until the answer is valid. ok is false when the
// learner stops or the input ends.
func (p *player) ask(question, help string, valid func(string) bool) (string, bool) {
	for {
		fmt.Fprint(p.out, question)
		line, err := p.in.ReadString('\n')
		line = strings.TrimSpace(line)
		if isStop(strings.ToLower(line)) || (err != nil && line == "") {
			fmt.Fprintln(p.out)
			return "", false
		}
		if valid(line) {
			return line, true
		}
		p.say("%s", help)
	}
}

// match returns the one option that starts with s, or "".
func match(options []string, s string) string {
	s, found := strings.ToLower(strings.TrimSpace(s)), ""
	for _, o := range options {
		if strings.ToLower(o) == s {
			return o
		}
		if s != "" && strings.HasPrefix(strings.ToLower(o), s) {
			if found != "" {
				return ""
			}
			found = o
		}
	}
	return found
}

func parsePercent(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(strings.TrimSuffix(s, "%")))
	if err != nil || n < 50 || n > 100 {
		return 0
	}
	return n
}

// confidence compares how sure the learner was with how often they were right.
func (p *player) confidence() {
	all := p.journal.state.Sure
	if len(all) == 0 {
		return
	}
	if len(all) < sureMin {
		p.say("After %d answers with a percentage you see how often you were right. You have %d.", sureMin, len(all))
		return
	}
	p.say("\nHow sure you were, and how often you were right, in the first answers to %d drills:", len(all))
	for _, b := range []struct{ low, high int }{{50, 69}, {70, 89}, {90, 100}} {
		n, right := 0, 0
		for _, a := range all {
			if a.Percent >= b.low && a.Percent <= b.high {
				n++
				if a.Right {
					right++
				}
			}
		}
		if n > 0 {
			p.say("  %d to %d percent sure: right %d of %d times", b.low, b.high, right, n)
		}
	}
}
