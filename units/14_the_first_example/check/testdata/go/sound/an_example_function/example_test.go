package pickup_test

import (
	"fmt"

	"bins.example/pickup"
)

func ExampleNext() {
	day, err := pickup.Next("paper", "2027-06-07")
	fmt.Println(day, err)
	// Output: 2027-06-10 <nil>
}
