// Command check runs the learner's program and holds it to the promises that
// the learner has made in promises.txt.
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/smithlings/toolinglings/internal/kit"
)

func main() { kit.Main("03_your_promises", check) }

const (
	long   = "a number with more than 8 digits"
	other  = "a line with something else than digits"
	empty  = "an empty line"
	others = "if one line is refused, the good ones are"
)

func check(c *kit.C) {
	promised := promises(c)
	c.Must(promised[long] == "refuse", "what you promise for a long number fits the letter of the bank",
		"with keep, 123456789 is a line with 9 digits", "with cut, 123456789 and 923456789 become the same member")
	c.Must(promised[other] == "refuse", "what you promise for 12a fits the letter of the bank",
		"with keep, a line has something else than digits in it")

	run := program(c)
	good := func(what, in, want string) {
		r := run(in)
		c.Expect(r.out == want && r.code == 0, what, describe(in, r))
	}
	good("42 becomes 00000042", "42\n", "00000042\n")
	good("the order stays, and doubles stay", "7\n300\n7\n", "00000007\n00000300\n00000007\n")
	good("eight digits stay as they are", "12345678\n99999999\n", "12345678\n99999999\n")
	good("zeros that are there already change nothing", "042\n010\n08\n", "00000042\n00000010\n00000008\n")
	good("the last line may end without a line break", "5\n6", "00000005\n00000006\n")

	refused := func(what, in, kept string, names ...string) {
		if promised[others] == "not printed" {
			kept = ""
		}
		r := run(in)
		seen := describe(in, r)
		c.Expect(r.code != 0, what+": the program ends with a code that is not 0", seen)
		c.Expect(r.out == kept, what+": the good lines are "+promised[others]+", as promised", seen)
		c.Expect(slices.ContainsFunc(names, func(name string) bool {
			return regexp.MustCompile(`(^|\W)` + regexp.QuoteMeta(name) + `($|\W)`).MatchString(r.err)
		}),
			what+": the message names the line or its number", seen)
	}
	refused("a number with 9 digits", "42\n123456789\n7\n", "00000042\n00000007\n", "123456789", "2")
	refused("a number with 25 digits", "42\n1234567890123456789012345\n", "00000042\n", "1234567890123456789012345", "2")
	refused("the line 12a", "42\n5\n12a\n7\n", "00000042\n00000005\n00000007\n", "12a", "3")
	refused("the line -5", "42\n5\n-5\n7\n", "00000042\n00000005\n00000007\n", "-5", "3")
	refused("the line +5", "42\n5\n+5\n7\n", "00000042\n00000005\n00000007\n", "+5", "3")
	refused("the line 1_000", "42\n5\n1_000\n7\n", "00000042\n00000005\n00000007\n", "1_000", "3")
	refused("the line 1e3", "42\n5\n1e3\n7\n", "00000042\n00000005\n00000007\n", "1e3", "3")
	refused("the line 0x1f", "42\n5\n0x1f\n7\n", "00000042\n00000005\n00000007\n", "0x1f", "3")
	refused("the line 1 2", "42\n5\n1 2\n7\n", "00000042\n00000005\n00000007\n", "1 2", "3")
	if promised[empty] == "skip" {
		good("an empty line is skipped, as promised", "42\n\n7\n", "00000042\n00000007\n")
	} else {
		refused("an empty line", "42\n5\n\n7\n", "00000042\n00000005\n00000007\n", "3", "empty")
	}
}

var line = regexp.MustCompile(`(?m)^(.+?),? (?:such as \S+ )?\(([^)]*)\):(.*)$`)

func promises(c *kit.C) map[string]string {
	data, err := os.ReadFile(filepath.Join(c.Dir, "promises.txt"))
	if !errors.Is(err, os.ErrNotExist) {
		c.Fail(err)
	}
	promised := map[string]string{}
	complete := true
	found := line.FindAllStringSubmatch(strings.ReplaceAll(string(data), "\r\n", "\n"), -1)
	for _, about := range []string{long, other, empty, others} {
		i := slices.IndexFunc(found, func(m []string) bool { return m[1] == about })
		if i < 0 {
			complete = c.Expect(false, "promises.txt has the line \""+about+"\"") && complete
			continue
		}
		word := strings.ToLower(strings.Trim(found[i][3], " \t."))
		choice := strings.Split(found[i][2], ", ")
		complete = c.Expect(slices.Contains(choice, word), "promises.txt has a promise for: "+about, fmt.Sprintf("it says %q", word)) && complete
		promised[about] = word
	}
	c.Must(complete, "all promises are made before the program is tried")
	return promised
}

type result struct {
	out, err string
	code     int
}

func describe(in string, r result) string {
	return fmt.Sprintf("in:       %q\nout:      %q\nmessages: %q\ncode:     %d", in, r.out, r.err, r.code)
}

// program finds the learner's pad and returns a function that runs it.
func program(c *kit.C) func(in string) result {
	files, err := filepath.Glob(filepath.Join(c.Dir, "pad.*"))
	c.Fail(err)
	c.Must(len(files) == 1, "there is one program called pad, such as pad.sh, pad.py, pad.js, pad.ts or pad.go", strings.Join(files, "\n"))
	file := files[0]
	var command []string
	switch filepath.Ext(file) {
	case ".sh":
		command = []string{"sh", file}
		if data, err := os.ReadFile(file); err == nil {
			if first, _, _ := strings.Cut(string(data), "\n"); strings.HasPrefix(first, "#!") && strings.Contains(first, "bash") {
				command[0] = "bash"
			}
		}
	case ".py":
		command = []string{"python3", file}
		if _, err := exec.LookPath("python3"); err != nil {
			command[0] = "python"
		}
	case ".js", ".mjs", ".cjs", ".ts", ".mts":
		command = []string{"node", file}
	case ".go":
		built := filepath.Join(c.Temp(), "pad")
		if runtime.GOOS == "windows" {
			built += ".exe"
		}
		r := c.Run(c.Temp(), "go", "build", "-o", built, file)
		c.Must(r.Code == 0, "pad.go can be built", r.Out)
		command = []string{built}
	default:
		c.Must(false, "the check knows how to start "+filepath.Base(file))
	}
	_, err = exec.LookPath(command[0])
	c.Must(err == nil, command[0]+" is installed, which runs "+filepath.Base(file))

	dir := c.Temp()
	return func(in string) result {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, command[0], command[1:]...)
		cmd.Dir = dir
		cmd.Stdin = strings.NewReader(in)
		cmd.WaitDelay = time.Second
		var out, messages bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &messages
		err := cmd.Run()
		c.Must(ctx.Err() == nil, "the program ends when its input ends", fmt.Sprintf("in: %q, stopped after a minute", in))
		var exit *exec.ExitError
		if err != nil && !errors.As(err, &exit) {
			c.Fail(err)
		}
		return result{strings.ReplaceAll(out.String(), "\r\n", "\n"), messages.String(), cmd.ProcessState.ExitCode()}
	}
}
