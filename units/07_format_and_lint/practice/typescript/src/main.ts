// The booking desk of a kayak club.
import { book } from "./desk.ts";
import { closes } from "./prices.ts";
import { bookings } from "./store.ts";

const [command, name = "", boat = ""] = process.argv.slice(2);
if (command === "book") {
	console.log(await book(name, boat));
} else if (command === "hours") {
	console.log(`9 to ${closes(new Date().getMonth() + 1)}`);
} else {
	for (const line of await bookings()) console.log(line);
}
