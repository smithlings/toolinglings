package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/smithlings/toolinglings/internal/kit"
)

// track is what differs between the languages.
type track struct {
	file    string
	needs   []string
	page    []string  // prints what the documentation says
	example string    // what an example looks like on that page
	has     string    // the demand for it, in words
	later   [2]string // the answer is a week too late
	swapped [2]string // the two arguments change places
}

var tracks = map[string]track{
	"go": {
		file:    "pickup.go",
		page:    []string{"go", "doc", "-ex", "Next"},
		example: `func ExampleNext`,
		has:     "the documentation has an example that go test can run",
		later:   [2]string{"AddDate(0, 0, wait)", "AddDate(0, 0, wait+7)"},
		swapped: [2]string{"Next(kind, day string)", "Next(day, kind string)"},
	},
	"typescript": {
		file: "src/pickup.ts", needs: []string{"node", "typedoc"},
		page:    []string{"sh", "-c", "typedoc --entryPoints src/pickup.ts --json page.json --logLevel Error && cat page.json"},
		example: `nextPickup\(\\?["']paper|nextPickup\(\\?["']glass|nextPickup\(\\?["']rest`,
		has:     "the documentation still has an example",
		later:   [2]string{"date.getUTCDate() + wait", "date.getUTCDate() + wait + 7"},
		swapped: [2]string{"nextPickup(kind: string, day: string)", "nextPickup(day: string, kind: string)"},
	},
	"python": {
		file: "pickup.py", needs: []string{"python3"},
		page:    []string{"python3", "-c", "import pickup; print(pickup.next_pickup.__doc__)"},
		example: `>>> .*next_pickup\(`,
		has:     "the documentation still has an example",
		later:   [2]string{"timedelta(days=wait)", "timedelta(days=wait + 7)"},
		swapped: [2]string{"next_pickup(kind: str, day: str)", "next_pickup(day: str, kind: str)"},
	},
}

var (
	day  = regexp.MustCompile(`20\d\d-\d\d-\d\d`)
	line = regexp.MustCompile(`(?m)^docs:[ \t]*(.*?)[ \t\r]*$`)
	// The call with the arguments in the old order, which Noor copied.
	old = regexp.MustCompile(`(?i)next(_?pickup)?\(\\?["']20`)
)

func main() { kit.Main("14_the_first_example", check) }

func check(c *kit.C) {
	t := tracks[c.Track]
	for _, name := range t.needs {
		c.Need(name)
	}
	text := read(c, "checks.txt")
	m := line.FindStringSubmatch(text)
	c.Must(m != nil && m[1] != "", "checks.txt has a command after docs:")

	page := c.Run(c.Copy(), t.page[0], t.page[1:]...)
	c.Must(page.Code == 0, "the documentation can be made", page.Out)
	c.Expect(!old.MatchString(page.Out), "the call that did not work is gone from the documentation")
	c.Expect(regexp.MustCompile(t.example).MatchString(page.Out), t.has, "the page says:\n"+shown(page.Out))

	r := c.Shell(c.Copy(), m[1])
	c.Must(r.Code == 0, "docs ends with 0 for your files", ends(r))
	falseDays(c, t, page.Out, m[1])
	source := read(c, t.file)
	for _, bad := range []struct {
		change [2]string
		what   string
	}{
		{t.later, "docs stops the build when the day in the example is no longer right"},
		{t.swapped, "docs stops the build when somebody swaps the two arguments again"},
	} {
		c.Must(strings.Count(source, bad.change[0]) == 1, "the code of the function is as it was", "we look for: "+bad.change[0])
		dir := c.Copy()
		c.Fail(os.WriteFile(filepath.Join(dir, t.file), []byte(strings.Replace(source, bad.change[0], bad.change[1], 1)), 0o644))
		r := c.Shell(dir, m[1])
		c.Expect(r.Code != 0, bad.what, ends(r))
	}
}

// falseDays writes wrong days into the learner's files, one at a time. When docs
// is content and the page shows such a day, then docs runs something else than
// what people copy.
func falseDays(c *kit.C, t track, page, docs string) {
	bad := ""
	c.Fail(filepath.WalkDir(c.Dir, func(path string, e os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() && (e.Name() == "node_modules" || e.Name() == ".git") {
			return filepath.SkipDir
		}
		if !e.Type().IsRegular() || !slices.Contains([]string{".go", ".ts", ".js", ".mjs", ".py", ".md", ".txt"}, filepath.Ext(path)) {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		name, err := filepath.Rel(c.Dir, path)
		if err != nil {
			return err
		}
		text := string(data)
		for _, at := range day.FindAllStringIndex(text, -1) {
			was := text[at[0]:at[1]]
			if !strings.Contains(page, was) {
				continue
			}
			wrong := "2031" + was[4:]
			dir := c.Copy()
			c.Fail(os.WriteFile(filepath.Join(dir, name), []byte(text[:at[0]]+wrong+text[at[1]:]), 0o644))
			// Making the page is slow, so docs comes first.
			if c.Shell(dir, docs).Code != 0 || c.Run(dir, t.page[0], t.page[1:]...).Out == page {
				continue
			}
			bad = fmt.Sprintf("in %s we wrote %s in place of %s: the page shows it, and docs ended with 0", name, wrong, was)
			return filepath.SkipAll
		}
		return nil
	}))
	c.Expect(bad == "", "docs stops the build when there is a wrong day in the documentation", bad)
}

// shown is the comment as the page has it. TypeDoc gives JSON.
func shown(page string) string {
	type part struct{ Text string }
	var doc struct {
		Children []struct {
			Signatures []struct {
				Comment struct {
					Summary   []part
					BlockTags []struct {
						Tag     string
						Content []part
					}
				}
			}
		}
	}
	if json.Unmarshal([]byte(page), &doc) != nil {
		return page
	}
	var b strings.Builder
	for _, child := range doc.Children {
		for _, s := range child.Signatures {
			for _, p := range s.Comment.Summary {
				b.WriteString(p.Text)
			}
			for _, tag := range s.Comment.BlockTags {
				b.WriteString("\n" + tag.Tag + "\n")
				for _, p := range tag.Content {
					b.WriteString(p.Text)
				}
			}
		}
	}
	return b.String()
}

func read(c *kit.C, name string) string {
	data, err := os.ReadFile(filepath.Join(c.Dir, name))
	c.Must(err == nil, "there is a file "+name)
	return string(data)
}

func ends(r kit.Result) string {
	return fmt.Sprintf("the command ended with %d\n%s", r.Code, r.Out)
}
