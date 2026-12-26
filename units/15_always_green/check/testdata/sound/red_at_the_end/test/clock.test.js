const test = require("node:test");
const assert = require("node:assert");
const { clock } = require("../src/next.js");

test("midnight", () => assert.equal(clock(1440), "00:00"));
