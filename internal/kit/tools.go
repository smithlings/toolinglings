// Package kit is what the runner and the checks of the units share: finding
// and fetching tools, and running commands on a copy of the learner's work.
package kit

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
)

// Tool is one entry of a unit's tools.json. guides/writing-units.md explains
// the fields.
type Tool struct {
	Name    string          `json:"name"`
	Kind    string          `json:"kind"` // download, npm or own
	Track   string          `json:"track,omitempty"`
	Why     string          `json:"why"`
	Page    string          `json:"page"`
	License string          `json:"license,omitempty"`
	Version string          `json:"version,omitempty"` // what setup fetches
	Min     string          `json:"min"`               // the oldest version that will do
	Ask     []string        `json:"ask"`               // arguments that print the version
	Size    string          `json:"size,omitempty"`
	Files   map[string]File `json:"files,omitempty"` // for download, by GOOS/GOARCH
	Folder  string          `json:"folder,omitempty"`
	Instead string          `json:"instead,omitempty"` // the tool that this one can replace
}

// File is a program to download, or an archive with the program in it.
type File struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
	Path   string `json:"path,omitempty"` // of the program in the archive
}

const (
	toolsDir  = ".tools"
	toolsFile = "tools.json"
)

// Tools reads the tools that a unit needs. A unit without the file needs none.
func Tools(unitDir string) ([]Tool, error) {
	file := filepath.Join(unitDir, toolsFile)
	data, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var tools []Tool
	if err := json.Unmarshal(data, &tools); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return tools, nil
}

// For keeps the tools that belong to track, and those that belong to none.
func For(tools []Tool, track string) []Tool {
	return slices.DeleteFunc(slices.Clone(tools), func(t Tool) bool { return t.Track != "" && t.Track != track })
}

// Bin is the folder in which setup puts the programs.
func Bin(root string) string { return filepath.Join(root, toolsDir, "bin") }

func program(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

// Find returns the path of a tool that is new enough: first the one that setup
// has fetched, then the learner's own. Without one, found says what is there.
func Find(root string, t Tool) (path, found string) {
	var tried []string
	own, _ := exec.LookPath(t.Name)
	candidates := []string{filepath.Join(Bin(root), program(t.Name)), own}
	script := ""
	if t.Kind == "npm" {
		script = npmScript(root, t.Name)
		candidates[0] = script
	}
	for _, path := range candidates {
		if path == "" || !exists(path) {
			continue
		}
		start := append([]string{path}, t.Ask...)
		if path == script {
			start = append([]string{"node"}, start...)
			path = filepath.Join(Bin(root), t.Name)
		}
		version := versionOf(start)
		if fits(version, t.Min) {
			return path, version
		}
		if version == "" {
			version = "a version that it does not tell"
		}
		tried = append(tried, version+" in "+path)
	}
	return "", strings.Join(tried, " and ")
}

var versionText = regexp.MustCompile(`\d+(\.\d+)+`)

func versionOf(start []string) string {
	out, err := exec.Command(start[0], start[1:]...).CombinedOutput()
	if err != nil {
		return ""
	}
	return versionText.FindString(string(out))
}

// fits says whether version is min or newer. A newer first number counts as
// another tool, because that is where behaviour may change. For tools that
// everybody has in many versions, min is written with a + at its end.
func fits(version, min string) bool {
	min, any := strings.CutSuffix(min, "+")
	have, want := numbers(version), numbers(min)
	if len(have) == 0 {
		return false
	}
	return slices.Compare(have, want) >= 0 && (any || have[0] == want[0])
}

func numbers(version string) []int {
	var all []int
	for text := range strings.SplitSeq(version, ".") {
		n, err := strconv.Atoi(text)
		if err != nil {
			return nil
		}
		all = append(all, n)
	}
	return all
}

// Wants is how a tool is named in a message, such as "git-cliff 2.14 or later".
func (t Tool) Wants() string { return t.Name + " " + strings.TrimSuffix(t.Min, "+") + " or later" }

// CheckTools looks for mistakes of the author.
func CheckTools(unitDir string, tools []Tool) []string {
	var problems []string
	for _, t := range tools {
		add := func(format string, args ...any) {
			problems = append(problems, toolsFile+": "+t.Name+": "+fmt.Sprintf(format, args...))
		}
		if t.Name == "" || t.Why == "" || t.Page == "" || t.Min == "" || len(t.Ask) == 0 {
			add("name, why, page, min and ask are needed")
		}
		if t.Kind != "own" && (t.Version == "" || !fits(t.Version, t.Min) || t.License == "" || t.Size == "") {
			add("version (not older than min), license and size are needed")
		}
		switch t.Kind {
		case "own":
		case "download":
			for _, platform := range []string{"linux/amd64", "darwin/arm64", "windows/amd64"} {
				if _, ok := t.Files[platform]; !ok {
					add("no file for %s", platform)
				}
			}
			for platform, f := range t.Files {
				if !strings.HasPrefix(f.URL, "https://") || len(f.SHA256) != 64 || !strings.Contains(f.URL, t.Version) {
					add("%s needs an https address with the version in it, and a sha256", platform)
				}
			}
		case "npm":
			if _, err := os.Stat(filepath.Join(unitDir, t.Folder, "package-lock.json")); t.Folder == "" || err != nil {
				add("folder has to hold package.json and package-lock.json")
			}
		default:
			add("kind is download, npm or own")
		}
	}
	return problems
}
