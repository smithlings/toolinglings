import assert from "node:assert/strict";
import { nextPickup } from "./pickup.ts";

assert.equal(nextPickup("paper", "2027-06-07"), "2027-06-10");
