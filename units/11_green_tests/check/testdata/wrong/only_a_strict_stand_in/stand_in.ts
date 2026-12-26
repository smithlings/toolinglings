import type { Store } from "./store.ts";

/** Stands in for the database in tests. It is quick and needs no file. */
export function standIn(): Store {
	const seats = new Map<string, string>();
	return {
		who: (seat) => seats.get(seat),
		put(seat, name) {
			if (seats.has(seat)) throw new Error(`${seat} is taken`);
			seats.set(seat, name);
		},
		remove: (seat) => void seats.delete(seat),
		together: (work) => work(),
	};
}
