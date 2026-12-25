// Noor's first program. She copied the call from the documentation.
package main

import (
	"fmt"

	"bins.example/pickup"
)

func main() {
	day, err := pickup.Next("2027-06-07", "paper")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(day)
}
