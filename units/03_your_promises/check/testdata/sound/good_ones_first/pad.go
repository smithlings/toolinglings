package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	code := 0
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		number := in.Text()
		if number == "" {
			continue
		}
		if len(number) > 8 || strings.Trim(number, "0123456789") != "" {
			fmt.Fprintf(os.Stderr, "not a member number: %q\n", number)
			code = 1
			continue
		}
		fmt.Println(strings.Repeat("0", 8-len(number)) + number)
	}
	os.Exit(code)
}
