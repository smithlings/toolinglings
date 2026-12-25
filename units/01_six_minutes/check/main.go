// Command check measures the three programs again and compares the result with
// what the learner has found.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/smithlings/toolinglings/internal/kit"
)

func main() { kit.Main("01_six_minutes", check) }

var names = []string{"a", "b", "c"}

func check(c *kit.C) {
	data, err := os.ReadFile(filepath.Join(c.Dir, "found.txt"))
	if !errors.Is(err, os.ErrNotExist) {
		c.Fail(err)
	}
	c.Must(err == nil, "there is a file found.txt")
	said := answers(string(data))
	complete := true
	for _, name := range names {
		word := said[name]
		complete = c.Expect(word == "busy" || word == "waiting", "found.txt says busy or waiting for "+name, fmt.Sprintf("it says %q", word)) && complete
	}
	server := letters.FindAllString(strings.ReplaceAll(said["server"], "none", ""), -1)
	c.Must(said["server"] != "" && (len(server) > 0 || said["server"] == "none"), "found.txt says whom a faster server helps", fmt.Sprintf("it says %q", said["server"]))
	if !complete {
		return
	}

	normals, fasts := measure(c)
	for i, name := range names {
		normal, fast := normals[i], fasts[i]
		is, unit, before, after := "waiting", "in all", normal.all, fast.all
		if normal.busy > time.Second/2 {
			is, unit, before, after = "busy", "of computing", normal.busy, fast.busy
		}
		// Only the kind that was found is compared with itself. Other
		// programs on this computer make waiting longer, and computing hardly.
		helped := after < before/2
		c.Expect(said[name] == is, fmt.Sprintf("what you say about %s fits a new measurement", name),
			fmt.Sprintf("it ran for %s and computed for %s of that", seconds(normal.all), seconds(normal.busy)))
		c.Expect(slices.Contains(server, name) == helped, fmt.Sprintf("a server that answers at once: your answer for %s fits", name),
			fmt.Sprintf("%s %s with this server, %s with the fast one", seconds(before), unit, seconds(after)))
	}
}

var (
	line    = regexp.MustCompile(`(?mi)^\s*(a|b|c|server)\s*:[ \t]*(.*?)[ \t\r.]*$`)
	letters = regexp.MustCompile(`\b[abc]\b`)
)

func answers(text string) map[string]string {
	said := map[string]string{}
	for _, m := range line.FindAllStringSubmatch(text, -1) {
		said[strings.ToLower(m[1])] = strings.ToLower(m[2])
	}
	return said
}

type times struct{ all, busy time.Duration }

// measure runs all programs at the same time, first as they are and then with
// a server that answers at once.
func measure(c *kit.C) (normal, fast [3]times) {
	var all sync.WaitGroup
	var failed [6]error
	for i, name := range names {
		all.Go(func() { normal[i], failed[i] = run(c, name) })
		all.Go(func() { fast[i], failed[i+3] = run(c, "-fast", name) })
	}
	all.Wait()
	c.Fail(errors.Join(failed[:]...))
	return normal, fast
}

func run(c *kit.C, args ...string) (times, error) {
	program := filepath.Join(c.Dir, "load")
	if runtime.GOOS == "windows" {
		program += ".exe"
	}
	cmd := exec.Command(program, args...)
	begin := time.Now()
	out, err := cmd.CombinedOutput()
	if err != nil {
		return times{}, fmt.Errorf("load %s: %w\n%s", strings.Join(args, " "), err, out)
	}
	return times{time.Since(begin), cmd.ProcessState.UserTime() + cmd.ProcessState.SystemTime()}, nil
}

func seconds(d time.Duration) string { return fmt.Sprintf("%.1f s", d.Seconds()) }
