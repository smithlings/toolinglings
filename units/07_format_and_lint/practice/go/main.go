// The booking desk of a kayak club.
package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	switch {
	case len(os.Args) == 4 && os.Args[1] == "book":
		fmt.Println(book(os.Args[2], os.Args[3]))
	case len(os.Args) == 2 && os.Args[1] == "hours":
		fmt.Printf("9 to %d\n", closes(int(time.Now().Month())))
	default:
		for _, line := range bookings() {
			fmt.Println(line)
		}
	}
}
