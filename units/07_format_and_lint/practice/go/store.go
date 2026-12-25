package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

const file = "bookings.txt"

func bookings() []string {
	text, err := os.ReadFile(file)
	if err != nil {
		return nil // nobody has booked yet
	}
	return strings.Split(strings.TrimSpace(string(text)), "\n")
}

// save writes the booking down. It fails if somebody has the boat already.
func save(name, boat string) error {
	for _, line := range bookings() {
		if strings.HasSuffix(line, " "+boat) {
			return fmt.Errorf("the %s boat is taken", boat)
		}
	}
	return add(file, name+" "+boat)
}

// count notes how often the desk is used. Nobody minds if a line is missing.
func count(what string) error { return add("usage.txt", what) }

func add(path, line string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(f, line)
	return errors.Join(err, f.Close())
}
