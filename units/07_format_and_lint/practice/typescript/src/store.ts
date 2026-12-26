import { appendFile, readFile } from "node:fs/promises";

const FILE = "bookings.txt";

export async function bookings(): Promise<string[]> {
	const text = await readFile(FILE, "utf8").catch(() => "");
	return text.split("\n").filter((line) => line !== "");
}

/** Writes the booking down. Fails if somebody has the boat already. */
export async function save(name: string, boat: string): Promise<void> {
	const taken = (await bookings()).some((line) => line.endsWith(` ${boat}`));
	if (taken) throw new Error(`the ${boat} boat is taken`);
	await appendFile(FILE, `${name} ${boat}\n`);
}

/** Counts how often the desk is used. Nobody minds if a line is missing. */
export async function count(what: string): Promise<void> {
	await appendFile("usage.txt", `${what}\n`);
}
