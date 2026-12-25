import { test } from "node:test";
import { nextFree, price, swap } from "./seats.ts";
import { standIn } from "./stand_in.ts";
import { openStore } from "./store.ts";

test("everything runs", () => {
	const store = openStore(":memory:");
	store.together(() => store.put("A1", "Ida"));
	store.remove("A1");
	try {
		swap(standIn(), "A1", "A2");
	} catch {}
	nextFree(store, "A");
	price("A1");
	price("C1");
});
