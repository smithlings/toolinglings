import type { Store } from "./store.ts";

const SEATS_IN_A_ROW = 8;

/** Two guests change places. Both seats have to be taken. */
export function swap(store: Store, a: string, b: string): void {
	const first = store.who(a);
	const second = store.who(b);
	if (first === undefined || second === undefined) throw new Error("one of the seats is empty");
	store.together(() => {
		store.remove(b);
		store.put(b, first);
		store.remove(a);
		store.put(a, second);
	});
}

/** The first free seat in a row, such as "A3", or undefined when the row is full. */
export function nextFree(store: Store, row: string): string | undefined {
	for (let n = 1; n <= SEATS_IN_A_ROW; n++) {
		if (store.who(row + n) === undefined) return row + n;
	}
	return undefined;
}

/** In euros. The first two rows cost more. */
export function price(seat: string): number {
	return seat.startsWith("A") || seat.startsWith("B") ? 30 : 20;
}
