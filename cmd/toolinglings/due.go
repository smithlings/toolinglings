package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// lookBack is the gate a learner fills in when a decision comes due.
const lookBack = "decisions/look_back.md"

func (p *player) dueDecisions() []*decision {
	var due []*decision
	for _, d := range p.journal.state.Decisions {
		if d.Closed == "" && d.Date <= p.today() {
			due = append(due, d)
		}
	}
	return due
}

// due lists the learner's decisions and handles those whose day has come.
func (p *player) due() error {
	unread, err := p.readDates()
	if err != nil {
		return err
	}
	decisions := slices.Clone(p.journal.state.Decisions)
	slices.SortStableFunc(decisions, func(a, b *decision) int { return strings.Compare(a.Date, b.Date) })
	open := 0
	for _, d := range decisions {
		if d.Closed != "" {
			continue
		}
		open++
		if d.Date > p.today() {
			p.say("%s  not yet    from %s, in %s", d.Date, d.Unit, slashed(p.journal.answerFile(d.Unit, d.Gate)))
			continue
		}
		if err := p.reviewDecision(d); err != nil {
			return err
		}
	}
	if open == 0 {
		p.say("No decision is waiting. At the end of a case you write one down.")
	}
	for _, line := range unread {
		p.say("%s", line)
	}
	return nil
}

func (p *player) reviewDecision(d *decision) error {
	unitID, gate := "decisions", d.Date+"_"+path.Base(d.Unit)
	file := p.journal.answerFile(unitID, gate)
	_, err := os.Stat(file)
	isNew := errors.Is(err, fs.ErrNotExist)
	if _, _, err := p.journal.openGate(unitID, gate, filepath.Join(p.root, filepath.FromSlash(lookBack))); err != nil {
		return err
	}
	r, text, err := p.journal.checkGate(unitID, gate, p.today())
	if err != nil {
		return err
	}
	if len(r.problems) > 0 {
		p.say("%s  now        from %s", d.Date, d.Unit)
		questions, first, err := p.journal.firstAnswers(d.Unit, d.Gate)
		if err == nil {
			p.say("  What you wrote then:")
			for _, q := range questions {
				p.say("    %s", q.heading)
				for line := range strings.Lines(own(first[q.heading], q.help)) {
					p.say("    | %s", strings.TrimRight(line, "\n"))
				}
			}
		}
		p.say("  Look back in %s, and then type due again.", slashed(file))
		if !isNew {
			for _, problem := range r.problems {
				p.say("    %s", problem)
			}
		}
		return nil
	}
	if err := p.journal.keepFirst(unitID, gate, text); err != nil {
		return err
	}
	if r.date != "" {
		p.say("%s  looked at. It comes back on %s.", d.Date, r.date)
	} else {
		p.say("%s  looked at. Your notes are in %s.", d.Date, slashed(file))
	}
	return p.journal.update(func(s *state) {
		for _, open := range s.Decisions {
			if *open == *d {
				open.Closed = p.today()
				if r.date != "" {
					s.Decisions = append(s.Decisions, &decision{Unit: d.Unit, Gate: d.Gate, Date: r.date, Again: true})
				}
				return
			}
		}
	})
}

// readDates takes the dates from the learner's files, so that they can change
// one, or add one that they had left out. unread says where it found none that
// it could read, although there is or was one.
func (p *player) readDates() (unread []string, err error) {
	var found []decision
	for _, u := range p.units {
		for _, part := range u.parts {
			if !part.gate || !slices.Contains(p.journal.progress(u).Passed, part.name) {
				continue
			}
			date, answer, asked, err := p.fileDate(u.id, part.name)
			if err != nil {
				return nil, err
			}
			if !asked {
				continue
			}
			noted := p.noted(u.id, part.name)
			file, example := slashed(p.journal.answerFile(u.id, part.name)), nextMonth(p.today())
			switch {
			case noted != nil && noted.Closed != "":
			case date != "" && (noted == nil || noted.Date != date):
				found = append(found, decision{Unit: u.id, Gate: part.name, Date: date})
			case date == "" && noted != nil:
				unread = append(unread, fmt.Sprintf("In %s there is no date that I can read. So %s stays. To change it, write one like %s.", file, noted.Date, example))
			case date == "" && strings.ContainsAny(answer, "0123456789"):
				unread = append(unread, fmt.Sprintf("In %s I cannot read the date. Please write it like %s.", file, example))
			}
		}
	}
	if len(found) == 0 {
		return unread, nil
	}
	return unread, p.journal.update(func(s *state) {
		for _, f := range found {
			i := slices.IndexFunc(s.Decisions, func(d *decision) bool { return d.Unit == f.Unit && d.Gate == f.Gate && !d.Again })
			if i < 0 {
				s.Decisions = append(s.Decisions, &f)
			} else {
				s.Decisions[i].Date = f.Date
			}
		}
	})
}

// noted returns the decision that belongs to the date in a gate, or nil.
func (p *player) noted(unitID, gate string) *decision {
	for _, d := range p.journal.state.Decisions {
		if d.Unit == unitID && d.Gate == gate && !d.Again {
			return d
		}
	}
	return nil
}

// fileDate reads the date in the learner's file. asked is false when the gate
// has no question for one, or when the file is not there.
func (p *player) fileDate(unitID, gate string) (date, answer string, asked bool, err error) {
	given, err := readText(p.journal.givenFile(unitID, gate))
	if err == nil {
		var mine string
		if mine, err = readText(p.journal.answerFile(unitID, gate)); err == nil {
			questions := parseGate(given)
			found := sections(questions, mine)
			for _, q := range questions {
				if q.date {
					answer = own(found[q.heading], q.help)
					date, _ = findDate(answer)
					return date, answer, true, nil
				}
			}
		}
	}
	if errors.Is(err, fs.ErrNotExist) {
		err = nil
	}
	return "", "", false, err
}
