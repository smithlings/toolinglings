const test = require("node:test");
const assert = require("node:assert");
const { nextBus } = require("../src/next.js");

var times = [360, 725, 1450];

test("the next bus", () => {
  assert.equal(nextBus(times, 400), "12:05");
});

test("a bus after midnight", () => {
  assert.equal(nextBus(times, 1430), "00:10");
});

test("too late", () => {
  assert.equal(nextBus(times, 1451), "no bus today");
});
