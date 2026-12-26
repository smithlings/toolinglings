// Package pickup knows when the bins are collected.
package pickup

import (
	"fmt"
	"time"
)

var weekday = map[string]time.Weekday{"paper": time.Thursday, "glass": time.Tuesday, "rest": time.Friday}

// Next is the next day on which this kind of bin is collected, from day on.
//
//	pickup.Next("2027-06-07", "paper") // 2027-06-10
func Next(kind, day string) (string, error) {
	want, ok := weekday[kind]
	if !ok {
		return "", fmt.Errorf("there is no bin for %q", kind)
	}
	from, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return "", err
	}
	wait := (int(want-from.Weekday()) + 7) % 7
	return from.AddDate(0, 0, wait).Format(time.DateOnly), nil
}
