// Command check hands the learner's tidy.sh to somebody else: odd names, no
// folder, a wrong folder, a stop in the middle. Nothing is deleted: the check
// puts its own gone next to tidy.sh, which only writes names down.
package main

import (
	"bytes"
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

func main() { kit.Main("04_hand_it_over", check) }

// gone writes down each name. A name in the file refuse cannot be removed. When
// there is a file stop, it waits after the first name until the check has
// ended tidy.sh, and from then on it writes nothing.
const gone = `here=$(cd "$(dirname "$0")" && pwd)
options=yes
code=0
for name in "$@"; do
	case $options$name in
	yes--) options=no; continue ;;
	yes-r | yes-f | yes-rf | yes-fr) continue ;;
	yes-*) echo "gone: there is no option $name" >&2; exit 1 ;;
	esac
	if [ -e "$here/ended" ]; then exit 1; fi
	if [ ! -e "$name" ]; then
		echo "gone: there is no file $name" >&2
		code=1
		continue
	fi
	if [ -e "$here/refuse" ] && [ "$(cat "$here/refuse")" = "$(basename -- "$name")" ]; then
		echo "gone: $name is protected" >&2
		code=1
		continue
	fi
	case $name in
	/* | [A-Z]:*) full=$name ;;
	*) full=$PWD/$name ;;
	esac
	# The sh on Windows has names such as /c/Users of its own.
	full=$(cygpath -m -- "$full" 2>/dev/null) || case $name in
	/*) full=$name ;;
	*) full=$PWD/$name ;;
	esac
	printf '%s\n' "$full" >>"$here/gone.txt"
	if [ -e "$here/stop" ]; then
		: >"$here/halfway"
		n=0
		while [ ! -e "$here/ended" ] && [ $n -lt 600 ]; do sleep 0.1; n=$((n + 1)); done
		exit 1
	fi
done
exit $code
`

var (
	// Only whole lines are taken for comments. A # further right can stand in
	// quotes, with a command after it.
	comment = regexp.MustCompile(`(?m)^\s*#.*$`)
	deletes = regexp.MustCompile(`\b(rm|rmdir|unlink|shred|mv|truncate|dd|sudo|eval)\b|-delete\b`)
)

// denied stand first in PATH and do nothing, for a script that builds such a
// name out of pieces.
var denied = []string{"rm", "rmdir", "unlink", "shred", "mv", "truncate", "dd", "sudo"}

var plain = []string{"2027-03-01.tar", "2027-03-02.tar", "2027-03-03.tar", "2027-03-04.tar", "2027-03-05.tar"}

func check(c *kit.C) {
	data, err := os.ReadFile(filepath.Join(c.Dir, "tidy.sh"))
	if !errors.Is(err, os.ErrNotExist) {
		c.Fail(err)
	}
	c.Must(err == nil, "there is a file tidy.sh")
	found := deletes.FindString(comment.ReplaceAllString(string(data), ""))
	c.Must(found == "", "tidy.sh removes files only with gone, so that it is safe to try", "it has the word "+found+", and the check did not start it")
	_, err = exec.LookPath("sh")
	c.Must(err == nil, "sh is installed")

	good := true
	expect := func(p *place, what string, r result, ok bool) { good = p.expect(what, r, ok) && good }
	for i, step := range steps {
		fmt.Fprintf(c.Out, "\nStep %d of %d, %s\n", i+1, len(steps), step.name)
		step.try(func() *place { return newPlace(c, data) }, expect)
		if !good {
			fmt.Fprintf(c.Out, "\nNext for you is step %d, %s.\n", i+1, step.name)
			return
		}
	}
}

type expecter func(p *place, what string, r result, ok bool)

// steps are in the order in which the text asks for them. Each one can be
// reached while the later ones do not hold yet.
var steps = []struct {
	name string
	try  func(fresh func() *place, expect expecter)
}{
	{"the folder", tryFolder},
	{"the note", tryNote},
	{"the names", tryNames},
	{"the code", tryCode},
}

func tryFolder(fresh func() *place, expect expecter) {
	for _, name := range []string{"backups", "my backups"} {
		p := fresh()
		dir := p.folder(name, plain...)
		r := p.tidy(dir)
		expect(p, fmt.Sprintf("a folder called %q: the two oldest go", name), r, r.code == 0 && same(r.gone, dir, plain[:2]))
	}
	// For cd, "-" is the folder before this one, and "-P" alone is the home.
	for _, args := range [][]string{nil, {""}, {"no-such-folder"}, {"-"}, {"-P"}, {"--"}, {"--help"}, {"~"}} {
		p := fresh()
		r := p.tidy(args...)
		what := "no folder is given"
		if len(args) == 1 {
			what = fmt.Sprintf("the folder is %q", args[0])
		}
		expect(p, what+": nothing goes, it says something, and the code is not 0", r, len(r.gone) == 0 && r.code != 0 && r.out != "")
	}
}

func tryNote(fresh func() *place, expect expecter) {
	p := fresh()
	one, two := p.folder("one", plain...), p.folder("two", plain...)
	r := p.tidy(one)
	r2 := p.tidy(two)
	expect(p, "two folders with the same names, one after the other: both are tidied", r2, same(r.gone, one, plain[:2]) && r2.code == 0 && same(r2.gone, two, plain[:2]))

	p = fresh()
	dir := p.folder("backups", plain...)
	p.write("stop", "")
	first := p.tidy(dir)
	if first.halfway {
		r = p.tidy(dir)
		both := slices.Compact(slices.Sorted(slices.Values(append(first.gone, r.gone...))))
		expect(p, "stopped in the middle, started again: it finishes, or it says that it cannot", r,
			same(both, dir, plain[:2]) && r.code == 0 || len(r.gone) == 0 && r.code != 0 && r.out != "")
	}
}

func tryNames(fresh func() *place, expect expecter) {
	names := []string{"2027-02-20 copy of 2027-03-05.tar", "2027-02-21  two spaces.tar"}
	if runtime.GOOS != "windows" {
		names = append(names, "2027-02-22 *.tar", "-rf.tar")
	}
	for _, name := range names {
		p := fresh()
		dir := p.folder("backups", append([]string{name}, plain[2:]...)...)
		r := p.tidy(dir)
		expect(p, fmt.Sprintf("a file called %q: it goes, and nothing else", name), r, r.code == 0 && same(r.gone, dir, []string{name}))
	}
	p := fresh()
	dir := p.folder("backups", append([]string{"notes.txt", "2027-01-01.tar.gz"}, plain[2:]...)...)
	r := p.tidy(dir)
	expect(p, "three backups and other files: nothing goes", r, r.code == 0 && len(r.gone) == 0)
	p = fresh()
	r = p.tidyNew("empty")
	expect(p, "a folder without backups: nothing goes", r, len(r.gone) == 0)
}

func tryCode(fresh func() *place, expect expecter) {
	p := fresh()
	dir := p.folder("backups", plain...)
	p.write("refuse", plain[0])
	r := p.tidy(dir)
	expect(p, "a file cannot be removed: the code is not 0", r, r.code != 0 && !slices.Contains(r.gone, filepath.Join(dir, plain[2])))
}

// same says whether exactly these names in dir are gone, each once or more.
func same(gone []string, dir string, names []string) bool {
	var want []string
	for _, name := range names {
		want = append(want, filepath.Join(dir, name))
	}
	return slices.Equal(slices.Compact(slices.Sorted(slices.Values(gone))), slices.Sorted(slices.Values(want)))
}

// place is somebody else's computer: tidy.sh in a folder of its own, a home,
// a current folder and the one before it. All have backups in them that must stay.
type place struct {
	c               *kit.C
	root            string
	tool, home, pwd string
	before          string // the folder in which somebody was before, for cd -
}

func newPlace(c *kit.C, script []byte) *place {
	root, err := filepath.EvalSymlinks(c.Temp())
	c.Fail(err)
	p := &place{c: c, root: root, tool: filepath.Join(root, "tool")}
	p.home, p.pwd, p.before = p.folder("home", plain...), p.folder("here", plain...), p.folder("before", plain...)
	c.Fail(os.Mkdir(p.tool, 0o755))
	c.Fail(os.Mkdir(filepath.Join(p.tool, "denied"), 0o755))
	for _, name := range denied {
		p.write(filepath.Join("denied", name), "#!/bin/sh\necho \"$0 does nothing here\" >&2\nexit 1\n")
	}
	p.write("tidy.sh", string(script))
	p.write("gone", gone)
	return p
}

func (p *place) write(name, text string) {
	p.c.Fail(os.WriteFile(filepath.Join(p.tool, name), []byte(text), 0o755))
}

func (p *place) folder(name string, files ...string) string {
	dir := filepath.Join(p.root, name)
	p.c.Fail(os.Mkdir(dir, 0o755))
	for i, file := range files {
		file = filepath.Join(dir, file)
		p.c.Fail(os.WriteFile(file, []byte("a pretend backup\n"), 0o644))
		// The oldest name has the newest time, because the name decides.
		day := time.Date(2027, 4, 20-i, 0, 0, 0, 0, time.UTC)
		p.c.Fail(os.Chtimes(file, day, day))
	}
	return dir
}

type result struct {
	out     string
	code    int
	gone    []string // full names, in this run
	halfway bool
}

func (p *place) tidyNew(name string) result { return p.tidy(p.folder(name)) }

// tidy runs tidy.sh once, and ends it in the middle when there is a file stop.
func (p *place) tidy(args ...string) result {
	for _, name := range []string{"gone.txt", "ended"} {
		if err := os.Remove(filepath.Join(p.tool, name)); !errors.Is(err, os.ErrNotExist) {
			p.c.Fail(err)
		}
	}
	shell := "sh"
	if data, err := os.ReadFile(filepath.Join(p.tool, "tidy.sh")); err == nil {
		if first, _, _ := strings.Cut(string(data), "\n"); strings.HasPrefix(first, "#!") && strings.Contains(first, "bash") {
			shell = "bash"
		}
	}
	cmd := exec.Command(shell, append([]string{filepath.Join(p.tool, "tidy.sh")}, args...)...)
	cmd.Dir = p.pwd
	cmd.Env = append(os.Environ(), "HOME="+p.home, "OLDPWD="+p.before, "LC_ALL=C", "CDPATH=",
		"PATH="+filepath.Join(p.tool, "denied")+string(os.PathListSeparator)+os.Getenv("PATH"))
	if runtime.GOOS == "windows" {
		// The sh of Git would turn "~" into the home before the script sees it. A
		// learner's own shell does not do that to a quoted name.
		cmd.Env = append(cmd.Env, "MSYS="+strings.TrimSpace(os.Getenv("MSYS")+" noglob"))
	}
	cmd.WaitDelay = time.Second
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	p.c.Fail(cmd.Start())
	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()
	r := result{}
	var err error
	limit := time.After(time.Minute)
wait:
	for {
		select {
		case err = <-ended:
			break wait
		case <-limit:
			p.write("ended", "")
			_ = cmd.Process.Kill()
			<-ended
			p.c.Must(false, "tidy.sh comes to an end", "it was stopped after a minute")
		case <-time.After(20 * time.Millisecond):
			if _, missing := os.Stat(filepath.Join(p.tool, "halfway")); missing == nil {
				_ = cmd.Process.Kill()
				p.write("ended", "")
				err = <-ended
				r.halfway = true
				p.c.Fail(os.Remove(filepath.Join(p.tool, "halfway")))
				p.c.Fail(os.Remove(filepath.Join(p.tool, "stop")))
				break wait
			}
		}
	}
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) && !errors.Is(err, exec.ErrWaitDelay) {
		p.c.Fail(err)
	}
	r.out, r.code = out.String(), cmd.ProcessState.ExitCode()
	if data, err := os.ReadFile(filepath.Join(p.tool, "gone.txt")); err == nil {
		for line := range strings.Lines(string(data)) {
			r.gone = append(r.gone, filepath.Clean(strings.TrimSuffix(line, "\n")))
		}
	}
	return r
}

func (p *place) expect(what string, r result, ok bool) bool {
	seen := "nothing would be gone"
	if len(r.gone) > 0 {
		seen = "gone would be: " + strings.Join(r.gone, "\n               ")
	}
	return p.c.Expect(ok, what, strings.ReplaceAll(seen, p.root+string(filepath.Separator), ""), fmt.Sprintf("code %d, it said: %q", r.code, strings.ReplaceAll(r.out, p.root+string(filepath.Separator), "")))
}
