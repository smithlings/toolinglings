// Command toolinglings shows units and drills one part at a time, keeps what the
// learner writes, fetches tools and starts the checks. guides/writing-units.md
// describes it. The content is in units/, and nothing here knows what it says.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/smithlings/toolinglings/internal/kit"
)

const usage = `usage: go run ./cmd/%s <command>

  start [name]   begin, or go on where you stopped
  list           show what there is and where you are
  setup name     say which tools a unit needs, and fetch them after a yes.
                 Only this command uses the network
  check name     look at what you did in work/, by trying it out
%s  due            your own decisions with a date, and those to look at again

  next [name]    like start, but it asks no key: it checks your answers and
                 shows what comes after them
  skip [name]    go on without an answer, or without the check. The runner
                 writes that down

  setup name --remove    delete the tools that setup has fetched for a unit
  setup name --yes       fetch without asking, for scripts

A unit with tracks also wants to know which one: check name go. The tracks are
go, typescript and python. A part of a name is enough. Ctrl+C stops at any
moment, and nothing is lost.

For authors: verify [name] checks the units and drills.
`

func main() {
	if len(os.Args) < 2 || os.Args[1] != "verify" {
		stop := make(chan os.Signal, 1)
		signal.Notify(stop, os.Interrupt)
		go func() {
			<-stop
			writing.Lock() // a file that is being written is finished first
			kit.CleanUp()
			fmt.Println("\nStopped. Your place and your texts are kept.")
			if len(os.Args) > 1 && (os.Args[1] == "check" || os.Args[1] == "setup") {
				os.Exit(kit.Stopped) // it has no result, and a script must see that
			}
			os.Exit(0)
		}()
	}
	if err := run(os.Args[1:], ".", os.Stdin, os.Stdout, time.Now()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		if errors.Is(err, fs.ErrPermission) {
			fmt.Fprintln(os.Stderr, "The runner has to write in this folder. Please copy the course to a folder of your own.")
		}
		os.Exit(1)
	}
}

// screen asks the terminal for its height and width. It returns 0, 0 when the
// input is not a terminal, or when the machine has no stty.
func screen(in io.Reader) (rows, cols int) {
	file, ok := in.(*os.File)
	if !ok {
		return 0, 0
	}
	info, err := file.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return 0, 0
	}
	stty := exec.Command("stty", "size")
	stty.Stdin = file
	out, err := stty.Output()
	if err != nil {
		return 0, 0
	}
	if n, _ := fmt.Sscan(string(out), &rows, &cols); n != 2 || rows < 1 || cols < 1 {
		return 0, 0
	}
	return rows, cols
}

func command() string {
	return strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe")
}

func run(args []string, root string, in io.Reader, out io.Writer, now time.Time) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		drill := ""
		if drills, err := loadDrills(root); err == nil && len(drills) > 0 {
			drill = "  drill          five short questions\n"
		}
		fmt.Fprintf(out, usage, command(), drill)
		return nil
	}
	if len(args) > 2 && args[0] != "setup" && args[0] != "check" {
		return errors.New("too many words. Type help to see the commands")
	}
	units, err := loadUnits(root)
	if err != nil {
		return err
	}
	if len(units) == 0 {
		return errors.New("there are no units here. Please run this in the top folder of the repo")
	}
	name := ""
	if len(args) > 1 {
		name = args[1]
	}
	if args[0] == "verify" {
		return verify(root, units, name, out, now)
	}
	journal, err := openJournal(filepath.Join(root, journalDir))
	if err != nil {
		return err
	}
	p := &player{root: root, units: units, journal: journal, work: filepath.Join(root, workDir), in: bufio.NewReader(in), out: out, now: now}
	p.rows, p.cols = screen(in)
	switch args[0] {
	case "list", "drill", "due":
		if name != "" {
			return fmt.Errorf("%s takes no name", args[0])
		}
	}
	switch args[0] {
	case "setup":
		return p.setup(args[1:])
	case "check":
		return p.check(args[1:])
	case "list":
		return p.list()
	case "drill":
		return p.drill()
	case "due":
		return p.due()
	case "start", "next", "skip":
		u := p.current()
		if name != "" {
			if u, err = findUnit(units, name); err != nil {
				return err
			}
		}
		if u == nil {
			p.say("You have been through everything here. drill and due are still there.")
			return nil
		}
		if args[0] == "start" {
			return p.start(u)
		}
		return p.next(u, args[0] == "skip")
	}
	return fmt.Errorf("there is no command %q. Type help to see the commands", args[0])
}
