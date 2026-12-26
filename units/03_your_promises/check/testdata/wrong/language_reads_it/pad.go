package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	code := 0
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		if in.Text() == "" {
			continue
		}
		n, err := strconv.Atoi(in.Text())
		if err != nil || n < 0 || n > 99999999 {
			fmt.Fprintf(os.Stderr, "not a member number: %q\n", in.Text())
			code = 1
			continue
		}
		fmt.Printf("%08d\n", n)
	}
	os.Exit(code)
}
