package kit

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Repo builds a Git history for the learner. A unit's build program uses it,
// so that names, dates and contents are fixed and the hashes are the same on
// every computer.
type Repo struct {
	Dir string
	err error
}

// NewRepo makes a repository in dir, which is there already. The settings are
// written into the repository and not into the learner's own.
func NewRepo(dir string) *Repo {
	r := &Repo{Dir: dir}
	r.Git("init", "--quiet", "--initial-branch=main")
	for _, setting := range [][2]string{{"user.name", "You"}, {"user.email", "you@example.org"}, {"core.autocrlf", "false"}, {"commit.gpgsign", "false"}} {
		r.Git("config", setting[0], setting[1])
	}
	return r
}

// Git runs one command and keeps its first error for Err.
func (r *Repo) Git(args ...string) { r.git(nil, args...) }

func (r *Repo) git(env []string, args ...string) {
	if r.err != nil {
		return
	}
	cmd := exec.Command("git", args...)
	cmd.Dir = r.Dir
	for _, v := range os.Environ() {
		if !strings.HasPrefix(v, "GIT_") {
			cmd.Env = append(cmd.Env, v)
		}
	}
	cmd.Env = append(cmd.Env, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull)
	cmd.Env = append(cmd.Env, env...)
	if out, err := cmd.CombinedOutput(); err != nil {
		r.err = fmt.Errorf("git %s: %w\n%s", strings.Join(args, " "), err, out)
	}
}

// Write puts a file into the folder, and Commit saves it.
func (r *Repo) Write(name, text string) { r.write(name, text, 0o644) }

// Script is Write for a file that can be started.
func (r *Repo) Script(name, text string) { r.write(name, text, 0o755) }

func (r *Repo) write(name, text string, mode os.FileMode) {
	if r.err != nil {
		return
	}
	file := filepath.Join(r.Dir, filepath.FromSlash(name))
	if r.err = os.MkdirAll(filepath.Dir(file), 0o755); r.err == nil {
		// Chmod too, because the file may be there with another mode.
		r.err = errors.Join(os.WriteFile(file, []byte(text), mode), os.Chmod(file, mode))
	}
}

// Commit saves everything in the folder. date looks like 2027-03-01, and
// another commit of the same day needs a time: 2027-03-01T14:00:00.
func (r *Repo) Commit(who, date, message string) {
	if !strings.Contains(date, "T") {
		date += "T09:00:00"
	}
	date += "+00:00"
	mail := strings.ToLower(strings.ReplaceAll(who, " ", ".")) + "@example.org"
	env := []string{
		"GIT_AUTHOR_NAME=" + who, "GIT_AUTHOR_EMAIL=" + mail, "GIT_AUTHOR_DATE=" + date,
		"GIT_COMMITTER_NAME=" + who, "GIT_COMMITTER_EMAIL=" + mail, "GIT_COMMITTER_DATE=" + date,
	}
	r.Git("add", "--all")
	if modesLost {
		r.markScripts()
	}
	r.git(env, "commit", "--quiet", "--allow-empty", "--no-verify", "--message", message)
}

// modesLost says that files here cannot be marked as executable. Git would then
// give the commits other hashes than the ones in the texts.
var modesLost = runtime.GOOS == "windows"

// markScripts tells Git which files are executable: those that begin with "#!".
func (r *Repo) markScripts() {
	if r.err != nil {
		return
	}
	cmd := exec.Command("git", "ls-files", "-z")
	cmd.Dir = r.Dir
	out, err := cmd.Output()
	if err != nil {
		r.err = err
		return
	}
	for name := range strings.SplitSeq(strings.TrimSuffix(string(out), "\x00"), "\x00") {
		data, err := os.ReadFile(filepath.Join(r.Dir, filepath.FromSlash(name)))
		if err == nil && strings.HasPrefix(string(data), "#!") {
			r.Git("update-index", "--chmod=+x", "--", name)
		}
	}
}

// Err returns the first error of all steps.
func (r *Repo) Err() error { return r.err }

// Build is the main function of a unit's build program. The runner has copied
// practice/ to the folder in the argument, and build adds the rest.
func Build(build func(r *Repo)) { BuildIn("", build) }

// BuildIn is Build for a repository that is only a part of the folder.
func BuildIn(name string, build func(r *Repo)) {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "please use: go run ./cmd/toolinglings start")
		os.Exit(Broken)
	}
	dir := filepath.Join(os.Args[1], filepath.FromSlash(name))
	err := os.MkdirAll(dir, 0o755)
	if err == nil {
		r := NewRepo(dir)
		build(r)
		err = r.Err()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(Broken)
	}
}
