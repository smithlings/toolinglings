// The box office. It asks the real database.
import { nextFree, price, swap } from "./seats.ts";
import { openStore } from "./store.ts";

const store = openStore(":memory:");
const guests = ["Ida", "Ben", "Zoe", "Tom", "Eva", "Max", "Lea"];
for (const [i, name] of guests.entries()) store.put(`A${i + 1}`, name);

const [command, a = "", b = ""] = process.argv.slice(2);
try {
	if (command === "swap") {
		swap(store, a, b);
		console.log(`${a} ${store.who(a)}, ${b} ${store.who(b)}`);
	} else if (command === "free") {
		const seat = nextFree(store, a);
		console.log(seat === undefined ? `row ${a} is full` : `${seat}, ${price(seat)} euros`);
	} else console.log("node desk.ts swap A1 A2, or node desk.ts free A");
} catch (err) {
	console.log((err as Error).message);
}
