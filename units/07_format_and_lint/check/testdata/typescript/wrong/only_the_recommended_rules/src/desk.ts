import { price } from "./prices.ts";
import { count, save } from "./store.ts";

export async function book(name: string, boat: string): Promise<string> {
	try {
		await save(name, boat);
	} catch (err) {
		return `Sorry, ${(err as Error).message}`;
	}
	void count("book"); // a missing line does no harm
	return `Booked: ${name}, ${boat} boat, ${price(2, 1)} euros`;
}
