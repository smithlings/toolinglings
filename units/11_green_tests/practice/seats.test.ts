import assert from "node:assert/strict";
import { test } from "node:test";
import { swap } from "./seats.ts";
import { standIn } from "./stand_in.ts";

test("two guests change places", () => {
	const store = standIn();
	store.put("A1", "Ida");
	store.put("A2", "Ben");
	swap(store, "A1", "A2");
	assert.equal(store.who("A1"), "Ben");
	assert.equal(store.who("A2"), "Ida");
});
