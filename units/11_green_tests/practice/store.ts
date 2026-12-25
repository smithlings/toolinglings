import { DatabaseSync } from "node:sqlite";

/** What the program needs from the place where the seats are kept. */
export interface Store {
	who(seat: string): string | undefined;
	put(seat: string, name: string): void;
	remove(seat: string): void;
	/** Does all of the work, or nothing of it when an error comes out. */
	together(work: () => void): void;
}

/** The real one: a table in SQLite. The file ":memory:" is gone when the program ends. */
export function openStore(file: string): Store {
	const db = new DatabaseSync(file);
	db.exec("CREATE TABLE IF NOT EXISTS seats (seat TEXT PRIMARY KEY, name TEXT NOT NULL) STRICT");
	return {
		who(seat) {
			const row = db.prepare("SELECT name FROM seats WHERE seat = ?").get(seat);
			return row === undefined ? undefined : String(row.name);
		},
		put(seat, name) {
			db.prepare("INSERT INTO seats (seat, name) VALUES (?, ?)").run(seat, name);
		},
		remove(seat) {
			db.prepare("DELETE FROM seats WHERE seat = ?").run(seat);
		},
		together(work) {
			db.exec("BEGIN");
			try {
				work();
				db.exec("COMMIT");
			} catch (err) {
				db.exec("ROLLBACK");
				throw err;
			}
		},
	};
}
