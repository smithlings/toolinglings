// Command build puts the program load into the learner's folder.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "please use: go run ./cmd/toolinglings start")
		os.Exit(2)
	}
	program := filepath.Join(os.Args[1], "load")
	if runtime.GOOS == "windows" {
		program += ".exe"
	}
	out, err := exec.Command("go", "build", "-o", program, "github.com/smithlings/toolinglings/units/01_six_minutes/build/load").CombinedOutput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n%s", err, out)
		os.Exit(1)
	}
}
