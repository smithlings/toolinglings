// Command check counts in PLAN.md. It does not know which plan is good, and it
// says so.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/smithlings/toolinglings/internal/kit"
)

const (
	complaints = 9
	things     = 3
	afternoon  = 4.0 // hours
)

func main() { kit.Main("17_one_afternoon", check) }

var number = regexp.MustCompile(`^[0-9.]+([^0-9./]|$)`)

type row struct {
	answer, hours, why string
}

func check(c *kit.C) {
	text, err := os.ReadFile(filepath.Join(c.Dir, "PLAN.md"))
	c.Must(err == nil, "there is a file PLAN.md")
	rows := read(string(text))

	var missing, silent, noHours, do []string
	sum := 0.0
	for i := range complaints {
		nr := strconv.Itoa(i + 1)
		r := rows[nr]
		switch r.answer {
		case "do":
			do = append(do, nr)
			hours, err := strconv.ParseFloat(strings.TrimRight(number.FindString(strings.Replace(r.hours, ",", ".", 1)), " hm"), 64)
			if strings.Contains(r.hours, "min") {
				hours /= 60
			}
			if err != nil || !(hours > 0) {
				noHours = append(noHours, nr)
			}
			sum += hours
		case "later", "no":
		default:
			missing = append(missing, nr)
		}
		if !strings.ContainsFunc(r.why, unicode.IsLetter) {
			silent = append(silent, nr)
		}
	}
	c.Expect(len(missing) == 0, "each of the nine has a do, a later or a no", "not: "+strings.Join(missing, ", "))
	c.Expect(len(do) > 0 && len(do) <= things, "there are one to three things to do", fmt.Sprintf("there are %d: %s", len(do), strings.Join(do, ", ")))
	c.Expect(len(noHours) == 0, "each thing to do has its hours", "not: "+strings.Join(noHours, ", "))
	c.Expect(sum <= afternoon, "they fit into four hours", fmt.Sprintf("together they are %g", sum))
	c.Expect(len(silent) == 0, "each of the nine has a reason, or somebody who hears about it", "not: "+strings.Join(silent, ", "))
	fmt.Fprintln(c.Out, "\nThis only counts. Whether it is a good plan, the check does not know.")
}

// first returns the first word of "do", "**do**" or "later, in January".
func first(text string) string {
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) })
	if len(words) == 0 {
		return ""
	}
	return words[0]
}

// read returns the rows of the table by their number.
func read(text string) map[string]row {
	rows := map[string]row{}
	for line := range strings.Lines(text) {
		cells := strings.Split(strings.Trim(strings.TrimSpace(line), "|"), "|")
		if len(cells) < 4 {
			continue
		}
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		rows[strings.TrimSuffix(cells[0], ".")] = row{first(cells[1]), cells[2], strings.Join(cells[3:], "|")}
	}
	return rows
}
