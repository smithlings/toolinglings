package pickup_test

import (
	"fmt"

	"bins.example/pickup"
)

func ExampleNext() {
	for _, kind := range []string{"paper", "glass"} {
		day, err := pickup.Next(kind, "2027-06-07")
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(day)
	}
	// Output:
	// 2027-06-10
	// 2027-06-08
}
