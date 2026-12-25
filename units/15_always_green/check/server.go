package main

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/smithlings/toolinglings/internal/kit"
)

// workflow is one file in .github/workflows.
type workflow struct {
	name string
	body map[string]any
}

// workflows reads all of them, after linter has found no mistake in them.
func workflows(c *kit.C, dir, linter string) []workflow {
	files, err := filepath.Glob(filepath.Join(dir, ".github", "workflows", "*.y*ml"))
	c.Fail(err)
	need(c, len(files) > 0, "there is a workflow in .github/workflows")
	var all []workflow
	for _, file := range files {
		name := filepath.Base(file)
		r := c.Run(dir, linter, "-no-color", "-shellcheck=", "-pyflakes=", ".github/workflows/"+name)
		c.Must(r.Code == 0, "actionlint finds no mistake in "+name, r.Out)
		text, err := os.ReadFile(file)
		c.Fail(err)
		value, err := parse(string(text))
		body, ok := value.(map[string]any)
		if err != nil || !ok {
			unknown(c, fmt.Sprint(name, ", ", err))
		}
		all = append(all, workflow{name, body})
	}
	return all
}

// unknown ends the check: GitHub may understand this, and the check does not.
func unknown(c *kit.C, what string) {
	c.Fail(errors.New("it knows only the common parts of a workflow, and not this one: " + strings.TrimSpace(what)))
}

// onPullRequest says whether each pull request to main starts w, and if not, why.
func (w workflow) onPullRequest() (bool, string) {
	const event = "pull_request"
	var filters any
	switch on := w.body["on"].(type) {
	case string:
		if on != event {
			return false, "it runs on: " + on
		}
	case []any:
		if !slices.Contains(on, any(event)) {
			return false, fmt.Sprint("it runs on: ", on)
		}
	case map[string]any:
		found := false
		if filters, found = on[event]; !found {
			return false, "it runs on: " + strings.Join(slices.Sorted(maps.Keys(on)), ", ")
		}
	}
	set, _ := filters.(map[string]any)
	for name, value := range set {
		list := texts(value)
		switch name {
		case "branches":
			if !slices.ContainsFunc(list, func(b string) bool { return b == "main" || b == "*" || b == "**" }) {
				return false, "only for pull requests to " + strings.Join(list, ", ")
			}
		case "types":
			if !slices.Contains(list, "opened") || !slices.Contains(list, "synchronize") {
				return false, "only when a pull request is " + strings.Join(list, ", ")
			}
		default:
			return false, "not for each one, because of " + name
		}
	}
	return true, ""
}

func texts(value any) []string {
	switch v := value.(type) {
	case string:
		return []string{v}
	case []any:
		var all []string
		for _, item := range v {
			all = append(all, fmt.Sprint(item))
		}
		return all
	}
	return nil
}

// serve does what the server does with the files in tree: each job in an empty
// folder, the steps one after the other. It returns whether the workflow is
// green, and what the steps printed. Steps with "uses" are not run, but
// actions/checkout puts the files there.
func serve(c *kit.C, w workflow, tree string) (green bool, log string) {
	jobs, _ := w.body["jobs"].(map[string]any)
	green = true
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(jobs)) {
		job, _ := jobs[name].(map[string]any)
		steps, _ := job["steps"].([]any)
		if len(steps) == 0 {
			unknown(c, "the job "+name+" without steps")
		}
		dir := filepath.Join(c.Temp(), "job")
		c.Fail(os.Mkdir(dir, 0o755))
		failed, outcomes := false, map[string]string{}
		if !starts(c, job["if"], failed, outcomes) {
			fmt.Fprintf(&b, "the job %s did not run, because of its if\n", name)
			continue
		}
		for _, s := range steps {
			step, _ := s.(map[string]any)
			uses, _ := step["uses"].(string)
			if strings.HasPrefix(uses, "actions/checkout@") {
				c.Fail(os.Remove(dir))
				c.Fail(kit.CopyDir(dir, tree))
			}
			run, _ := step["run"].(string)
			if run == "" {
				continue
			}
			id, _ := step["id"].(string)
			if !starts(c, step["if"], failed, outcomes) {
				outcomes[id] = "skipped"
				continue
			}
			result := command(c, dir, w, job, step, run)
			fmt.Fprintf(&b, "> %s\n%s\nexit code %d\n", strings.TrimSpace(run), ends(result.Out), result.Code)
			outcomes[id] = "success"
			if result.Code != 0 {
				outcomes[id] = "failure"
				failed = failed || step["continue-on-error"] != "true"
			}
		}
		if failed && job["continue-on-error"] != "true" {
			green = false
		}
	}
	return green, b.String()
}

var outcome = regexp.MustCompile(`^steps\.([\w-]+)\.outcome(==|!=)'(\w+)'$`)

// starts says whether a job or a step with this condition runs in a pull
// request. outcomes has the results of the steps before it, by their id.
func starts(c *kit.C, condition any, failed bool, outcomes map[string]string) bool {
	text, _ := condition.(string)
	text = strings.TrimSuffix(strings.TrimPrefix(text, "${{"), "}}")
	text = strings.ReplaceAll(strings.ReplaceAll(text, " ", ""), `"`, "'")
	switch text {
	case "", "success()", "true", "github.event_name=='pull_request'":
		return !failed
	case "failure()":
		return failed
	case "always()", "!cancelled()", "success()||failure()", "failure()||success()":
		return true
	case "false", "github.event_name=='push'", "github.event_name!='pull_request'", "github.ref=='refs/heads/main'":
		return false
	}
	always := false
	for _, prefix := range []string{"always()&&", "!cancelled()&&", "failure()&&"} {
		if rest, ok := strings.CutPrefix(text, prefix); ok {
			always, text = prefix != "failure()&&" || failed, rest
		}
	}
	m := outcome.FindStringSubmatch(text)
	if m == nil {
		unknown(c, "if: "+text)
	}
	return (always || !failed) && (outcomes[m[1]] == m[3]) == (m[2] == "==")
}

func command(c *kit.C, dir string, w workflow, job, step map[string]any, run string) kit.Result {
	if strings.Contains(run, "${{") {
		unknown(c, "run: "+run)
	}
	if _, ok := job["container"]; ok {
		unknown(c, "container")
	}
	file := filepath.Join(c.Temp(), "step.sh")
	c.Fail(os.WriteFile(file, []byte(run+"\n"), 0o644))
	args := []string{"CI=true"}
	for _, part := range []map[string]any{w.body, job, step} {
		set, _ := part["env"].(map[string]any)
		for _, name := range slices.Sorted(maps.Keys(set)) {
			args = append(args, fmt.Sprintf("%s=%v", name, set[name]))
		}
	}
	// This is how GitHub starts a step on Linux, with and without "shell: bash".
	switch shell := setting(w, job, step, "shell"); shell {
	case nil:
		args = append(args, "bash", "-e", file)
	case "bash":
		args = append(args, "bash", "--noprofile", "--norc", "-eo", "pipefail", file)
	case "sh":
		args = append(args, "sh", "-e", file)
	default:
		unknown(c, fmt.Sprint("shell: ", shell))
	}
	if sub, ok := setting(w, job, step, "working-directory").(string); ok {
		dir = filepath.Join(dir, sub)
	}
	return c.Run(dir, "env", args...)
}

// setting looks for a value in the step, and then in the defaults of the job and
// of the workflow.
func setting(w workflow, job, step map[string]any, name string) any {
	if value, ok := step[name]; ok {
		return value
	}
	for _, part := range []map[string]any{job, w.body} {
		defaults, _ := part["defaults"].(map[string]any)
		run, _ := defaults["run"].(map[string]any)
		if value, ok := run[name]; ok {
			return value
		}
	}
	return nil
}

// need stops the check when ok is false, and says nothing when it is true.
func need(c *kit.C, ok bool, what string, seen ...string) {
	if !ok {
		c.Must(false, what, seen...)
	}
}

// ends returns the last lines of what a step has printed.
func ends(text string) string {
	all := strings.Split(strings.TrimSpace(text), "\n")
	return strings.Join(all[max(0, len(all)-4):], "\n")
}
