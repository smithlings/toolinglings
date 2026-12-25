const WEEKDAY: Record<string, number> = { paper: 4, glass: 2, rest: 5 };

/**
 * The next day on which this kind of bin is collected, from `day` on.
 *
 * @example
 * ```ts
 * nextPickup("paper", "2027-06-07"); // 2027-06-11
 * ```
 */
export function nextPickup(kind: string, day: string): string {
	const want = WEEKDAY[kind];
	if (want === undefined) throw new Error(`there is no bin for "${kind}"`);
	const date = new Date(`${day}T00:00:00Z`);
	const wait = (want - date.getUTCDay() + 7) % 7;
	date.setUTCDate(date.getUTCDate() + wait);
	return date.toISOString().slice(0, 10);
}
