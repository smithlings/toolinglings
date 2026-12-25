package main

const program = `// Command tickets says what a ticket for the pool costs.
//
//	go run . 15 wednesday    one ticket
//	go run . table           all tickets
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	prices, err := read("prices.txt")
	if err != nil {
		stop(err)
	}
	if len(os.Args) == 2 && os.Args[1] == "table" {
		table(prices)
		return
	}
	if len(os.Args) != 3 {
		stop("please use: go run . AGE DAY   or: go run . table")
	}
	age, err := strconv.Atoi(os.Args[1])
	if err != nil {
		stop(err)
	}
	fmt.Println(euro(price(prices, age, os.Args[2])))
}

// price returns what somebody of this age pays on this day, in cents.
func price(prices map[string]int, age int, day string) int {
	if age < prices["kid_from"] {
		return 0
	}
	if isKid(prices, age) {
		return prices["kid"]
	}
	return prices["adult"]
}

func isKid(prices map[string]int, age int) bool {
	return age >= prices["kid_from"] && age <= prices["kid_until"]
}

// read returns the numbers in the file with the prices.
func read(name string) (map[string]int, error) {
	text, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	prices := map[string]int{}
	for line := range strings.Lines(string(text)) {
		words := strings.Fields(line)
		if len(words) == 0 || words[0] == "#" {
			continue
		}
		if len(words) != 2 {
			return nil, fmt.Errorf("%s: this line is not a name and a number: %s", name, line)
		}
		if prices[words[0]], err = strconv.Atoi(words[1]); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}
	return prices, nil
}

func table(prices map[string]int) {
	fmt.Println("age      wednesday  other days")
	for from := 0; from < 100; {
		wednesday, other := price(prices, from, "wednesday"), price(prices, from, "monday")
		to := from
		for to+1 < 100 && price(prices, to+1, "wednesday") == wednesday && price(prices, to+1, "monday") == other {
			to++
		}
		fmt.Printf("%2d - %2d  %9s  %10s\n", from, to, euro(wednesday), euro(other))
		from = to + 1
	}
}

func euro(cents int) string {
	if cents == 0 {
		return "free"
	}
	return fmt.Sprintf("%d.%02d", cents/100, cents%100)
}

func stop(why any) {
	fmt.Fprintln(os.Stderr, "tickets:", why)
	os.Exit(1)
}
`

const pricesText = `# prices in cents
adult 550

kid 300
kid_from 4
kid_until 14
`

const deskText = `# Kids at the desk

- Kids from 4 to 14 pay 3.00.
- A kid under 4 is free.
- Kids under 10 only come in with an adult.
- The last tickets are sold at 19:00. The pool closes at 20:00.
- In a thunderstorm everybody leaves the water. The tickets stay valid, and
  whoever wants to go home gets a stamp for another day.
- A lost ticket is in the list of today, under the time.
- Dogs wait outside. There is water for them next to the bicycles.
`

const readmeText = `# Tickets for the pool

The prices are in prices.txt. The desk sees them on its screen, and
docs/kids.md hangs next to it.

A kid is somebody who is not an adult yet, and no baby.
`

const daysText = `package main

// kidPrice returns what a kid pays on this day.
func kidPrice(prices map[string]int, day string) int {
	if day == "wednesday" {
		return prices["kid_wednesday"]
	}
	return prices["kid"]
}
`
