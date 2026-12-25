package main

import "fmt"

func book(name, boat string) string {
	if err := save(name, boat); err != nil {
		return "Sorry, " + err.Error()
	}
	_ = count("book") //nolint:errcheck // a missing line does no harm
	return fmt.Sprintf("Booked: %s, %s boat, %d euros", name, boat, price(2, 1))
}
