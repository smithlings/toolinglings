// This program adds the files that were never formatted. They are not in
// practice/, because the course checks the format of all files there.
package main

import "github.com/smithlings/toolinglings/internal/kit"

const deskGo = `package main

import "fmt"

func book(name, boat string) string {
  save(name, boat)
  count("book")
  return fmt.Sprintf("Booked: %s, %s boat, %d euros",name,boat,price(2,1))
}
`

const deskTS = `import { price } from "./prices.ts";
import { count, save } from "./store.ts";

export async function book(name: string, boat: string): Promise<string> {
  save(name,boat);
  count("book")
  return ` + "`Booked: ${name}, ${boat} boat, ${price(2,1)} euros`" + `
}
`

func main() {
	kit.Build(func(r *kit.Repo) {
		r.Write("go/desk.go", deskGo)
		r.Write("typescript/src/desk.ts", deskTS)
		r.Write(".gitignore", "bookings.txt\nusage.txt\n")
		r.Commit("Mia", "2027-05-28", "Show the price at the desk")
	})
}
