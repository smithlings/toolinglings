package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/smithlings/toolinglings/internal/kit"
)

const (
	spec     = "openapi.json"
	released = "released.json"
)

var line = regexp.MustCompile(`(?m)^(drift|breaking):[ \t]*(.*?)[ \t\r]*$`)

func main() { kit.Main("13_openapi", check) }

func check(c *kit.C) {
	c.Need("oasdiff")
	commands := map[string]string{}
	for _, m := range line.FindAllStringSubmatch(read(c, filepath.Join(c.Dir, "checks.txt")), -1) {
		commands[m[1]] = m[2]
	}
	practice := filepath.Join(c.Unit, "practice")
	c.Must(read(c, filepath.Join(c.Dir, released)) == read(c, filepath.Join(practice, released)),
		released+" is still the file that Karim has")
	for _, name := range []string{"drift", "breaking"} {
		c.Must(commands[name] != "", "checks.txt has a command after "+name+":")
	}

	// The learner's commands on a server of ours, changed in types.go. The file
	// is written again from it when follow is true.
	try := func(name, old, new string, follow bool, file ...string) kit.Result {
		dir := c.Copy()
		sources, err := filepath.Glob(filepath.Join(dir, "*.go"))
		c.Fail(err)
		for _, f := range sources {
			if !strings.HasSuffix(f, "_test.go") { // drift may be a test
				c.Fail(os.Remove(f))
			}
		}
		for _, f := range []string{"main.go", "describe.go", "types.go"} {
			text := read(c, filepath.Join(practice, f))
			if f == "types.go" {
				text = replace(c, text, `json:"back_on"`, `json:"back"`)
				text = replace(c, text, old, new)
			}
			c.Fail(os.WriteFile(filepath.Join(dir, f), []byte(text), 0o644))
		}
		text := read(c, filepath.Join(practice, spec))
		if follow {
			r := c.Run(dir, "go", "run", ".", "describe")
			if r.Code != 0 {
				c.Fail(fmt.Errorf("describe: %s", r.Out))
			}
			text = r.Out
		}
		if len(file) == 2 {
			text = replace(c, text, file[0], file[1])
		}
		c.Fail(os.WriteFile(filepath.Join(dir, spec), []byte(text), 0o644))
		return quiet(c, dir, name, commands[name])
	}

	r := try("drift", "", "", false)
	c.Expect(r.Code == 0, "drift says nothing when the file and the server agree", r.Out)
	r = try("drift", `json:"free"`, `json:"available"`, false)
	c.Expect(r.Code != 0, "drift refuses a server with a name that is not in the file", ends(r))
	r = try("drift", "", "", false, `"maximum": 14`, `"maximum": 28`)
	c.Expect(r.Code != 0, "drift refuses a file that promises 28 days when the server gives 14", ends(r))

	note := "Free bool   `json:\"free\"`\n\tNote string `json:\"note,omitempty\"`"
	r = try("drift", "Free bool   `json:\"free\"`", note, false)
	c.Expect(r.Code != 0, "drift refuses a server with one more field than the file", ends(r))
	r = try("drift", "Free bool   `json:\"free\"`", note, true)
	c.Expect(r.Code == 0, "drift says nothing about a new field that is in both", r.Out)
	r = try("breaking", "Free bool   `json:\"free\"`", note, true)
	c.Expect(r.Code == 0, "breaking lets a new field in an answer pass", r.Out)
	r = try("breaking", `max:"14"`, `max:"28"`, true)
	c.Expect(r.Code == 0, "breaking lets a longer loan pass", r.Out)
	for _, bad := range [][3]string{
		{"a field with a new name", `json:"name"`, `json:"title"`},
		{"a field that the app now has to send", `json:"days,omitempty"`, `json:"days"`},
		{"a shorter loan", `max:"14"`, `max:"7"`},
	} {
		r = try("breaking", bad[1], bad[2], true)
		c.Expect(r.Code != 0, "breaking refuses "+bad[0], ends(r))
	}

	for _, name := range []string{"drift", "breaking"} {
		r := quiet(c, c.Copy(), name, commands[name])
		c.Expect(r.Code == 0, name+" says nothing about your file and your server", r.Out)
	}
	r = c.Run(c.Copy(), "go", "run", ".", "ask", "POST", "/loans", `{"tool":1,"member":"Ida"}`)
	var loan struct{ Back string }
	_, body, _ := strings.Cut(r.Out, " ")
	err := json.Unmarshal([]byte(body), &loan)
	c.Expect(err == nil && loan.Back == "2027-06-14", "Karim's app finds the day in the field back", r.Out)
}

func read(c *kit.C, file string) string {
	data, err := os.ReadFile(file)
	if os.IsNotExist(err) && strings.HasPrefix(file, c.Dir) {
		c.Must(false, "there is a file "+filepath.Base(file))
	}
	c.Fail(err)
	return string(data)
}

func replace(c *kit.C, text, old, new string) string {
	if !strings.Contains(text, old) {
		c.Fail(fmt.Errorf("%q is not in the practice files", old))
	}
	if old == "" {
		return text
	}
	return strings.Replace(text, old, new, 1)
}

func ends(r kit.Result) string {
	return fmt.Sprintf("the command ended with %d\n%s", r.Code, r.Out)
}

// quiet runs a command and expects that no file has changed.
func quiet(c *kit.C, dir, name, command string) kit.Result {
	before := contents(c, dir)
	r := c.Shell(dir, command)
	after := contents(c, dir)
	for _, f := range slices.Sorted(maps.Keys(before)) {
		if before[f] != after[f] {
			c.Must(false, name+" only looks and changes no file", "it changed "+f)
		}
	}
	return r
}

func contents(c *kit.C, dir string) map[string]string {
	files := map[string]string{}
	entries, err := os.ReadDir(dir)
	c.Fail(err)
	for _, e := range entries {
		if e.Type().IsRegular() {
			files[e.Name()] = read(c, filepath.Join(dir, e.Name()))
		}
	}
	return files
}
