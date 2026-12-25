import assert from "node:assert/strict";
import { test } from "node:test";
import { nextFree, price, swap } from "./seats.ts";
import { openStore } from "./store.ts";
import { standIn } from "./stand_in.ts";

test("two guests change places in the real table", () => {
	const store = openStore(":memory:");
	store.put("A1", "Ida");
	store.put("A2", "Ben");
	swap(store, "A1", "A2");
	assert.deepEqual([store.who("A1"), store.who("A2")], ["Ben", "Ida"]);
});

test("the next free seat, up to the last one of the row", () => {
	const store = standIn();
	assert.equal(nextFree(store, "A"), "A1");
	for (let n = 1; n <= 7; n++) store.put(`A${n}`, "guest");
	assert.equal(nextFree(store, "A"), "A8");
	store.put("A8", "guest");
	assert.equal(nextFree(store, "A"), undefined);
});

test("the prices", () => {
	assert.deepEqual([price("A1"), price("B8"), price("C1")], [30, 30, 20]);
});
