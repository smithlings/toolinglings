// Runs each example of the form `nextPickup(...); // answer` in pickup.ts.
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { nextPickup } from "./src/pickup.ts";

const found = [...readFileSync("src/pickup.ts", "utf8").matchAll(/^ \* (nextPickup\(.*\)); \/\/ (.+)$/gm)];
assert.notEqual(found.length, 0, "no example found");
for (const [, call, answer] of found) assert.equal(new Function("nextPickup", `return ${call}`)(nextPickup), answer, call);
