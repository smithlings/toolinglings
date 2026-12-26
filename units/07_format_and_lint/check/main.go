package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/smithlings/toolinglings/internal/kit"
)

// track is what differs between the languages.
type track struct {
	desk, main string // files
	good       string // desk without the fault, well formatted
	fault      [2]string
	elsewhere  func(files map[string]string) // the same kind of fault in another file
	run        []string
}

var tracks = map[string]track{
	"go": {
		desk: "desk.go", main: "main.go",
		good:  "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n)\n\nfunc book(name, boat string) string {\n\tif err := save(name, boat); err != nil {\n\t\treturn fmt.Sprintf(\"Not booked: %v\", err)\n\t}\n\tif err := count(\"book\"); err != nil {\n\t\tfmt.Fprintln(os.Stderr, err)\n\t}\n\treturn fmt.Sprintf(\"Booked: %s, %s boat, %d euros\", name, boat, price(2, 1))\n}\n",
		fault: [2]string{"\tif err := save(name, boat); err != nil {\n\t\treturn fmt.Sprintf(\"Not booked: %v\", err)\n\t}\n", "\tsave(name, boat)\n"},
		elsewhere: func(files map[string]string) {
			files["main.go"] = strings.Replace(files["main.go"], "\tdefault:\n", "\tdefault:\n\t\tsave(\"Club\", \"canoe\")\n", 1)
		},
		run: []string{"go", "run", "."},
	},
	"typescript": {
		desk: "src/desk.ts", main: "src/main.ts",
		good:  "import { price } from \"./prices.ts\";\nimport { count, save } from \"./store.ts\";\n\nexport async function book(name: string, boat: string): Promise<string> {\n\tawait save(name, boat);\n\tvoid count(\"book\");\n\treturn `Booked: ${name}, ${boat} boat, ${price(2, 1)} euros`;\n}\n",
		fault: [2]string{"\tawait save(", "\tsave("},
		elsewhere: func(files map[string]string) {
			files["src/club.ts"] = "import { save } from \"./store.ts\";\n\nexport async function reserve(): Promise<void> {\n\tsave(\"Club\", \"canoe\");\n}\n"
		},
		run: []string{"node", "src/main.ts"},
	},
}

var line = regexp.MustCompile(`(?m)^(format|lint):[ \t]*(.*?)[ \t\r]*$`)

func main() { kit.Main("07_format_and_lint", check) }

func check(c *kit.C) {
	t := tracks[c.Track]
	if c.Track == "go" {
		c.Need("golangci-lint")
	} else {
		c.Need("node")
		c.Need("biome")
	}
	text, err := os.ReadFile(filepath.Join(c.Dir, "checks.txt"))
	c.Must(err == nil, "there is a file checks.txt", fmt.Sprint(err))
	commands := map[string]string{}
	for _, m := range line.FindAllStringSubmatch(string(text), -1) {
		commands[m[1]] = m[2]
	}
	for _, name := range []string{"format", "lint"} {
		c.Must(commands[name] != "", "checks.txt has a command after "+name+":")
	}

	// The learner's settings on code of ours, so that a rule is tried and not a file.
	try := func(name string, change func(files map[string]string)) kit.Result {
		dir := c.Copy()
		files := map[string]string{t.desk: t.good}
		for _, f := range []string{t.main, sibling(t.desk, "prices"), sibling(t.desk, "store")} {
			data, err := os.ReadFile(filepath.Join(c.Unit, "practice", c.Track, f))
			c.Fail(err)
			files[f] = string(data)
		}
		change(files)
		sources, err := filepath.Glob(filepath.Join(dir, filepath.Dir(t.desk), "*"+filepath.Ext(t.desk)))
		c.Fail(err)
		for _, f := range sources {
			c.Fail(os.Remove(f))
		}
		for f, data := range files {
			c.Fail(os.WriteFile(filepath.Join(dir, f), []byte(data), 0o644))
		}
		return quiet(c, dir, name, commands[name])
	}
	same := func(map[string]string) {}
	swap := func(file string, pair [2]string) func(map[string]string) {
		return func(files map[string]string) {
			if !strings.Contains(files[file], pair[0]) {
				c.Fail(fmt.Errorf("%s has no %q", file, pair[0]))
			}
			files[file] = strings.Replace(files[file], pair[0], pair[1], 1)
		}
	}

	r := try("format", same)
	c.Expect(r.Code == 0, "format says nothing about well formatted code", r.Out)
	r = try("format", func(files map[string]string) { files[t.desk] = strings.ReplaceAll(files[t.desk], "\t", "  ") })
	c.Expect(r.Code != 0, "format refuses a file with spaces where the others have tabs", ends(r))
	r = try("lint", same)
	c.Expect(r.Code == 0, "lint says nothing about correct code with prices in it", r.Out)
	r = try("lint", swap(t.desk, t.fault))
	c.Expect(r.Code != 0, "lint refuses a desk that does not look whether the booking was saved", ends(r))
	r = try("lint", t.elsewhere)
	c.Expect(r.Code != 0, "lint refuses the same mistake in another file", ends(r))

	for _, name := range []string{"format", "lint"} {
		r := quiet(c, c.Copy(), name, commands[name])
		c.Expect(r.Code == 0, name+" says nothing about your code", r.Out)
	}
	dir := c.Copy()
	for _, f := range []string{"bookings.txt", "usage.txt"} {
		if err := os.Remove(filepath.Join(dir, f)); err != nil && !os.IsNotExist(err) {
			c.Fail(err)
		}
	}
	desk := func(args ...string) kit.Result {
		return c.Run(dir, t.run[0], append(slices.Clone(t.run[1:]), args...)...)
	}
	first, second := desk("book", "Ida", "red"), desk("book", "Ben", "red")
	c.Expect(strings.Contains(first.Out, "Booked: Ida"), "Ida books the red boat", first.Out)
	c.Expect(!strings.Contains(second.Out, "Booked: Ben"), "Ben, who comes later, is not told that he has the red boat", second.Out)
	list := desk()
	c.Expect(strings.TrimSpace(list.Out) == "Ida red", "the list has Ida and nobody else", list.Out)
}

func sibling(file, name string) string {
	return filepath.ToSlash(filepath.Join(filepath.Dir(file), name+filepath.Ext(file)))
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
	c.Fail(filepath.WalkDir(dir, func(path string, e os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() && (e.Name() == "node_modules" || e.Name() == ".git") {
			return filepath.SkipDir
		}
		if !e.Type().IsRegular() {
			return nil
		}
		data, err := os.ReadFile(path)
		rel, _ := filepath.Rel(dir, path)
		files[filepath.ToSlash(rel)] = string(data)
		return err
	}))
	return files
}
