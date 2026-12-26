package main

// price is the price of a boat in euros.
func price(hours, seats int) int {
	switch {
	case hours <= 2:
		return 9 * seats
	case hours <= 5:
		return 17 * seats
	}
	return 25 * seats
}

// closes is the hour at which the club closes. In July and August it is later.
func closes(month int) int {
	if month == 7 || month == 8 {
		return 21
	}
	return 19
}
