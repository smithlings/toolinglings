// The board at the bus stop. Times are minutes after midnight, and a bus that
// leaves after midnight has a number above 1440.

function clock(minutes) {
  const hours = Math.floor(minutes / 60) % 24;
  return `${String(hours).padStart(2, "0")}:${String(minutes % 60).padStart(2, "0")}`;
}

// nextBus says when the next bus leaves.
function nextBus(times, now) {
  const next = times.find((time) => time >= now);
  return next === undefined ? "no bus today" : clock(next);
}

module.exports = { nextBus, clock };
