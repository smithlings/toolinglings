// Command build makes the repository of the pool: main, a branch with a change
// that does two things, and a branch of a colleague.
package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/smithlings/toolinglings/internal/kit"
)

func main() { kit.Build(build) }

func build(r *kit.Repo) {
	r.Write(".gitignore", "*.out\n")
	r.Write("go.mod", "module example.org/tickets\n\ngo 1.23\n")
	r.Write("main.go", program)
	r.Write("prices.txt", pricesText)
	r.Write("docs/kids.md", deskText)
	r.Write("README.md", readmeText)
	r.Commit("Lena", "2026-04-20", "Prices for the summer")

	r.Git("switch", "--quiet", "--create", "wednesday")
	r.Write("main.go", strings.Replace(program, `return prices["kid"]`, `return kidPrice(prices, day)`, 1))
	r.Write("days.go", daysText)
	r.Write("prices.txt", pricesText+"kid_wednesday 200\n")
	r.Write("docs/kids.md", deskText+"- On Wednesday kids pay 2.00.\n")
	r.Commit("Omar", "2026-05-04", "Wednesday is cheaper for kids\n\nThe town pays the rest, from June to August.\n")

	r.Git("switch", "--quiet", "--create", "cleanup", "main")
	renamed := strings.NewReplacer("isKid", "isChild", "A kid", "A child", "Kids", "Children", "kids", "children", "kid", "child")
	r.Write("main.go", renamed.Replace(program))
	r.Write("prices.txt", strings.Replace(renamed.Replace(pricesText), "14", "15", 1))
	r.Write("docs/children.md", strings.Replace(renamed.Replace(deskText), "14", "15", 1))
	r.Write("README.md", renamed.Replace(readmeText))
	if r.Err() == nil {
		if err := os.Remove(filepath.Join(r.Dir, "docs", "kids.md")); err != nil {
			panic(err)
		}
	}
	r.Commit("You", "2026-05-06", "Clean up")
	r.Git("switch", "--quiet", "main")
}
