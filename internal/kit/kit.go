package kit

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"time"
)

// What a check can end with. The runner turns it into words.
const (
	Good   = 0
	NotYet = 1
	Broken = 2 // the check itself failed
	NotRun = 3 // a tool is missing

	Stopped = 130 // by Ctrl+C, as shells count it
)

const commandTime = 2 * time.Minute

// C is one run of a unit's check.
type C struct {
	Root  string // of the course
	Unit  string // folder of the unit
	Dir   string // what the learner has worked on. A check never writes there
	Track string // go, typescript, python, or "" when the unit has none
	Out   io.Writer

	temp   string
	remove func() error // deletes temp
	notYet bool
}

type stop struct {
	status int
	text   string
}

// Main runs a unit's check on the folder and the track in the arguments.
func Main(unit string, check func(*C)) {
	if len(os.Args) != 4 {
		fmt.Fprintf(os.Stderr, "please use: go run ./cmd/toolinglings check %s\n", unit)
		os.Exit(Broken)
	}
	root := os.Args[1]
	c := &C{Root: root, Unit: filepath.Join(root, "units", unit), Dir: os.Args[2], Track: os.Args[3], Out: os.Stdout}
	stopped := make(chan os.Signal, 1)
	signal.Notify(stopped, os.Interrupt)
	go func() {
		<-stopped
		stopWork()
		CleanUp()
		os.Exit(Stopped)
	}()
	os.Exit(Do(c, check))
}

// Do runs check and returns how it ended.
func Do(c *C, check func(*C)) (status int) {
	defer func() {
		if c.temp != "" {
			if err := c.remove(); err != nil {
				fmt.Fprintln(c.Out, err)
			}
		}
		switch s := recover().(type) {
		case nil:
		case stop:
			if s.text != "" {
				fmt.Fprintln(c.Out, s.text)
			}
			status = s.status
		default:
			panic(s)
		}
	}()
	check(c)
	if c.notYet {
		return NotYet
	}
	return Good
}

// Expect prints one line about something the learner's work should do. what
// says it so that it is true when ok. When it is not, the lines of seen tell
// what happened, and never how to repair it.
func (c *C) Expect(ok bool, what string, seen ...string) bool {
	if ok {
		fmt.Fprintf(c.Out, "ok       %s\n", what)
		return true
	}
	c.notYet = true
	fmt.Fprintf(c.Out, "not yet  %s\n", what)
	for _, text := range seen {
		for line := range strings.Lines(strings.TrimSpace(text)) {
			fmt.Fprintf(c.Out, "           %s\n", strings.TrimRight(line, "\n"))
		}
	}
	return false
}

// Must is Expect, and it ends the check when ok is false, because the rest
// would make no sense.
func (c *C) Must(ok bool, what string, seen ...string) {
	if !c.Expect(ok, what, seen...) {
		panic(stop{status: NotYet})
	}
}

// Fail ends the check because the check itself cannot go on.
func (c *C) Fail(err error) {
	if err != nil {
		panic(stop{Broken, "The check itself does not work here, and that is not your fault: " + err.Error()})
	}
}

// Need returns the path of a tool from the unit's tools.json. Without it the
// check ends as "not run".
func (c *C) Need(name string) string {
	tools, err := Tools(c.Unit)
	c.Fail(err)
	for _, t := range For(tools, c.Track) {
		if t.Name != name {
			continue
		}
		path, found := Find(c.Root, t)
		if path != "" {
			return path
		}
		text := "not run, needs " + t.Wants()
		if found != "" {
			text += ". Found " + found
		}
		if t.Kind == "own" {
			text += "\n" + t.Page + " says how to install it."
		} else {
			text += fmt.Sprintf("\nThis fetches it into the folder .tools: go run ./cmd/toolinglings setup %s %s", filepath.Base(c.Unit), c.Track)
		}
		panic(stop{NotRun, strings.TrimSpace(text)})
	}
	c.Fail(fmt.Errorf("%s is not in %s", name, toolsFile))
	return ""
}

// Temp returns a new empty folder that is deleted after the check.
func (c *C) Temp() string {
	if c.temp == "" {
		temp, remove, err := makeTemp("", "toolinglings-")
		c.Fail(err)
		c.temp, c.remove = temp, remove
		c.Fail(os.Mkdir(filepath.Join(temp, "home"), 0o755))
	}
	dir, err := os.MkdirTemp(c.temp, "")
	c.Fail(err)
	return dir
}

// Copy returns a copy of the learner's folder, with its Git history. The check
// can do there what it likes.
func (c *C) Copy() string {
	dir := filepath.Join(c.Temp(), "copy")
	var err error
	work(func() { err = CopyDir(dir, c.Dir) })
	c.Fail(err)
	return dir
}

// CopyDir copies a folder with its links and file modes. target must not be
// there yet.
func CopyDir(target, source string) error {
	return filepath.WalkDir(source, func(path string, e os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		to := filepath.Join(target, rel)
		info, err := e.Info()
		if err != nil {
			return err
		}
		switch {
		case e.IsDir():
			return os.MkdirAll(to, 0o755)
		case info.Mode()&os.ModeSymlink != 0:
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			return os.Symlink(link, to)
		case !info.Mode().IsRegular():
			return nil // a socket or the like
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		// Git makes its objects read-only, and the owner may still write here.
		out, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm()|0o200)
		if err != nil {
			return err
		}
		_, err = io.Copy(out, in)
		return errors.Join(err, out.Close())
	})
}

// Result is what a command did.
type Result struct {
	Out  string // what it printed, on both outputs
	Code int
}

// Run starts a command in dir and waits for it. A code that is not 0 is a
// result like any other. The command does not see the learner's own Git
// settings, and it finds the tools of setup first.
func (c *C) Run(dir, name string, args ...string) Result {
	if c.temp == "" {
		c.Temp()
	}
	if script := npmScript(c.Root, name); script != "" && !strings.ContainsAny(name, `/\`) {
		name, args = "node", append([]string{script}, args...)
	}
	ctx, cancel := context.WithTimeout(context.Background(), commandTime)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = Env(c.Root, filepath.Join(c.temp, "home"))
	if !strings.ContainsAny(name, `/\`) {
		if own := filepath.Join(Bin(c.Root), program(name)); exists(own) {
			cmd.Path, cmd.Err = own, nil
		}
	}
	cmd.WaitDelay = 5 * time.Second
	var out []byte
	var err error
	work(func() { out, err = cmd.CombinedOutput() })
	var exit *exec.ExitError
	switch {
	case ctx.Err() != nil:
		return Result{string(out) + "\nstopped after " + commandTime.String(), -1}
	case errors.As(err, &exit):
		return Result{string(out), exit.ExitCode()}
	}
	c.Fail(err)
	return Result{string(out), 0}
}

// Shell runs a line in sh, the way a hook or a CI step does.
func (c *C) Shell(dir, line string) Result { return c.Run(dir, "sh", "-c", line) }

func exists(file string) bool {
	_, err := os.Stat(file)
	return err == nil
}

// Env is the environment for a command: the tools of setup come first in PATH,
// and Git sees neither the learner's settings nor a repository around it.
func Env(root, home string) []string {
	var env []string
	for _, v := range os.Environ() {
		name, _, _ := strings.Cut(v, "=")
		if strings.HasPrefix(name, "GIT_") || name == "PATH" || name == "LEFTHOOK" || name == "NO_COLOR" {
			continue
		}
		env = append(env, v)
	}
	return append(env,
		"PATH="+Bin(root)+string(os.PathListSeparator)+os.Getenv("PATH"),
		"NO_COLOR=1", "GIT_PAGER=cat", "GIT_TERMINAL_PROMPT=0",
		"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+filepath.Join(home, "gitconfig"),
		"GIT_AUTHOR_NAME=You", "GIT_AUTHOR_EMAIL=you@example.org",
		"GIT_COMMITTER_NAME=You", "GIT_COMMITTER_EMAIL=you@example.org")
}
