// Command load is the program of the unit 01_six_minutes. The learner measures it
// from outside. Reading this file first would spoil the unit.
package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"time"
)

const (
	travel = 20 * time.Millisecond // there and back, for each question
	parts  = 120000
	looks  = 20
)

// kind says how a program spends its time.
type kind struct {
	questions int           // how often it asks the server
	thinks    time.Duration // how long the server needs for one answer
	careful   bool          // whether it searches the whole list for each part
}

var kinds = map[string]kind{
	"a": {questions: 1, careful: true},
	"b": {questions: 1, thinks: 3 * time.Second},
	"c": {questions: 150},
}

type options struct{ log, where, fast bool }

func main() {
	var opt options
	name := ""
	for _, arg := range os.Args[1:] {
		switch arg {
		case "-log":
			opt.log = true
		case "-where":
			opt.where = true
		case "-fast": // only for the check
			opt.fast = true
		default:
			name = arg
		}
	}
	k, ok := kinds[name]
	if !ok {
		fmt.Fprintln(os.Stderr, "usage: load [-log] [-where] a, b or c")
		os.Exit(2)
	}
	if err := load(k, opt); err != nil {
		fmt.Fprintln(os.Stderr, "load:", err)
		os.Exit(1)
	}
}

func load(k kind, opt options) error {
	if opt.fast {
		k.thinks = 0
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(k.thinks)
		fmt.Fprint(w, "ok")
	}))
	defer server.Close()

	fmt.Println("loading the parts ...")
	finished := make(chan error)
	begin := time.Now()
	go func() { finished <- work(k, opt, server.URL) }()
	if opt.where {
		return watch(finished)
	}
	if err := <-finished; err != nil {
		return err
	}
	if opt.log {
		fmt.Printf("%7.2f s  finished\n", time.Since(begin).Seconds())
	}
	fmt.Printf("ready, %d parts\n", parts)
	return nil
}

func work(k kind, opt options, url string) error {
	begin := time.Now()
	for i := range k.questions {
		asked := time.Now()
		if err := askServer(url); err != nil {
			return err
		}
		if opt.log {
			fmt.Printf("%7.2f s  question %3d, answer after %4d ms\n",
				asked.Sub(begin).Seconds(), i+1, time.Since(asked).Milliseconds())
		}
	}
	readParts(k.careful)
	return nil
}

func askServer(url string) error {
	time.Sleep(travel)
	answer, err := http.Get(url)
	if err != nil {
		return err
	}
	defer answer.Body.Close()
	_, err = io.Copy(io.Discard, answer.Body)
	return err
}

func readParts(careful bool) {
	var known []uint64
	for i := range parts {
		number := uint64(i) * 2654435761
		if !careful || !isKnown(known, number) {
			known = append(known, number)
		}
	}
}

//go:noinline
func isKnown(known []uint64, number uint64) bool {
	for _, k := range known {
		if k == number {
			return true
		}
	}
	return false
}

// watch looks at the working program again and again and counts what it was
// doing.
func watch(finished chan error) error {
	seen := map[string]int{}
	n := 0
	for {
		select {
		case err := <-finished:
			if err != nil {
				return err
			}
			fmt.Printf("looked %d times, and the program was here:\n", n)
			for _, place := range []string{"isKnown", "readParts", "askServer"} {
				if seen[place] > 0 {
					fmt.Printf("  %-10s %d times\n", place, seen[place])
				}
			}
			return nil
		case <-time.After(3 * time.Second / looks):
			if place := lookOnce(); place != "" {
				n++
				seen[place]++
			}
		}
	}
}

func lookOnce() string {
	buf := make([]byte, 1<<16)
	stacks := string(buf[:runtime.Stack(buf, true)])
	for stack := range strings.SplitSeq(stacks, "\n\n") {
		if !strings.Contains(stack, "main.work(") {
			continue
		}
		for _, place := range []string{"isKnown", "readParts", "askServer"} {
			if strings.Contains(stack, "main."+place+"(") {
				return place
			}
		}
	}
	return ""
}
