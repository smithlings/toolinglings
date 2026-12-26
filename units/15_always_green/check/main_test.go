package main

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/smithlings/toolinglings/internal/kit"
	"github.com/smithlings/toolinglings/internal/kittest"
)

func TestAnswers(t *testing.T) { kittest.Answers(t, check, "") }

func TestTexts(t *testing.T) { kittest.Blocks(t, "", 4, "node", "actionlint") }

// The workflows of the last part, on a small project of each kind.
func TestOwnProject(t *testing.T) {
	text, err := os.ReadFile("../09_in_your_own_project.md")
	if err != nil {
		t.Fatal(err)
	}
	blocks := regexp.MustCompile("(?s)```yaml\n(.*?)```").FindAllSubmatch(text, -1)
	if len(blocks) != 2 {
		t.Fatalf("found %d workflows, want 2", len(blocks))
	}
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	projects := []map[string]string{
		{
			"package.json":      `{"name":"a","version":"1.0.0","scripts":{"lint":"node --check a.js","types":"node --check a.js","test":"node --test"}}`,
			"package-lock.json": `{"name":"a","version":"1.0.0","lockfileVersion":3,"packages":{"":{"name":"a","version":"1.0.0"}}}`,
			"a.js":              "",
			"a.test.js":         "require('node:assert').equal(1, 1);\n",
		},
		{
			"go.mod":    "module example.org/a\n\ngo 1.27\n",
			"a.go":      "package a\n",
			"a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {\n\tif 1 != 1 {\n\t\tt.Error()\n\t}\n}\n",
		},
	}
	broken := strings.NewReplacer("equal(1, 1)", "equal(1, 2)", "1 != 1", "1 != 2")
	c := &kit.C{Root: root, Unit: filepath.Join(root, "units", "15_always_green"), Out: t.Output()}
	status := kit.Do(c, func(c *kit.C) {
		c.Need("node")
		linter := c.Need("actionlint")
		for i, files := range projects {
			for _, good := range []bool{true, false} {
				dir := c.Temp()
				write(c, dir, ".github/workflows/check.yml", string(blocks[i][1]))
				for name, text := range files {
					if !good {
						text = broken.Replace(text)
					}
					write(c, dir, name, text)
				}
				w := workflows(c, dir, linter)[0]
				if ok, why := w.onPullRequest(); !ok {
					t.Error(why)
				}
				if green, log := serve(c, w, dir); green != good {
					t.Errorf("project %d: green is %v, want %v\n%s", i, green, good, log)
				}
			}
		}
	})
	if status == kit.NotRun {
		t.Skip("a tool is missing")
	} else if status != kit.Good {
		t.Errorf("status %d", status)
	}
}

func TestParse(t *testing.T) {
	const text = `# a comment
name: "a: b" # and one here
on: [push, 'pull_request']
jobs:
  one:
    steps:
    - uses: x/y@v1
      with:
        n: 24
    - run: |
        a # not a comment
          b

        c
      if: ${{ always() }}
    - run: >-
        d
        e
  two: {}
  three: { a: "1", b: c }
`
	want := map[string]any{
		"name": "a: b", "on": []any{"push", "pull_request"},
		"jobs": map[string]any{
			"one": map[string]any{"steps": []any{
				map[string]any{"uses": "x/y@v1", "with": map[string]any{"n": "24"}},
				map[string]any{"run": "a # not a comment\n  b\n\nc\n", "if": "${{ always() }}"},
				map[string]any{"run": "d e\n"},
			}},
			"two":   map[string]any{},
			"three": map[string]any{"a": "1", "b": "c"},
		},
	}
	if got, err := parse(text); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("parse = %#v, %v\nwant %#v", got, err, want)
	}
	for _, bad := range []string{"a: &x 1", "a: *x", "a: 1\na: 2", "a: 1\n   b: 2", "a: {b: [1]}", "a: {b}", "a:\n\t- b"} {
		if got, err := parse(bad); err == nil {
			t.Errorf("parse(%q) = %#v, want an error", bad, got)
		}
	}
}
