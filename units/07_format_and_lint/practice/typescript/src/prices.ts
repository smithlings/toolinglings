/** The price of a boat in euros. */
export function price(hours: number, seats: number): number {
	if (hours <= 2) return 9 * seats;
	if (hours <= 5) return 17 * seats;
	return 25 * seats;
}

/** The hour at which the club closes. In July and August it is later. */
export function closes(month: number): number {
	return month === 7 || month === 8 ? 21 : 19;
}
