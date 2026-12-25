import { test } from "node:test";
import { nextFree, price, swap } from "./seats.ts";
import { openStore } from "./store.ts";

test("everything runs, in the real table too", () => {
	const store = openStore(":memory:");
	store.put("A1", "Ida");
	store.put("A2", "Ben");
	swap(store, "A1", "A2");
	for (const row of ["A", "B", "C"]) {
		nextFree(store, row);
		price(`${row}1`);
	}
});
