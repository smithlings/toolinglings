// This program makes the history of the unit's practice repository.
package main

import "github.com/smithlings/toolinglings/internal/kit"

func main() {
	kit.Build(func(r *kit.Repo) {
		r.Commit("Mila", "2026-05-04", "Put the tours of all piers here")
		r.Write("tours/North Pier.txt", "08:30 Ferry to the island\n10:00 Harbour round\n14:00 Harbour round\n9.15 Seals, in good weather\n")
		r.Commit("Mila", "2026-06-12", "North Pier: add the boat to the seals")
	})
}
