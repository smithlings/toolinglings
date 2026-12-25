// Noor's first program. She copied the call from the documentation.
import { nextPickup } from "./pickup.ts";

try {
	console.log(nextPickup("2027-06-07", "paper"));
} catch (err) {
	console.log((err as Error).message);
}
