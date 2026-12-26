package kit

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestFits(t *testing.T) {
	for _, tt := range []struct {
		version, min string
		want         bool
	}{
		{"2.14.2", "2.14", true},
		{"2.9.0", "2.14", false},
		{"2.13.9", "2.14", false},
		{"3.0.0", "2.14", false},
		{"3.0.0", "2.14+", true},
		{"24.21.0", "22.18+", true},
		{"", "1.0", false},
	} {
		if got := fits(tt.version, tt.min); got != tt.want {
			t.Errorf("fits(%q, %q) = %v", tt.version, tt.min, got)
		}
	}
}

const hello = "#!/bin/sh\necho hello 1.2.3\n"

func archive(t *testing.T, end string) []byte {
	t.Helper()
	var b bytes.Buffer
	if end == ".zip" {
		w := zip.NewWriter(&b)
		f, err := w.Create("dir/hello")
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(f, hello)
		w.Close()
		return b.Bytes()
	}
	z := gzip.NewWriter(&b)
	w := tar.NewWriter(z)
	w.WriteHeader(&tar.Header{Name: "./dir/hello", Size: int64(len(hello)), Mode: 0o644})
	io.WriteString(w, hello)
	w.Close()
	z.Close()
	return b.Bytes()
}

func TestFetch(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the program here is a shell script")
	}
	for _, end := range []string{".tar.gz", ".zip", ""} {
		data := []byte(hello)
		if end != "" {
			data = archive(t, end)
		}
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(data) }))
		defer server.Close()
		root := t.TempDir()
		tool := Tool{Name: "hello-tool", Kind: "download", Min: "1.2", Files: map[string]File{
			runtime.GOOS + "/" + runtime.GOARCH: {URL: server.URL + "/hello" + end, SHA256: strings.Repeat("0", 64), Path: "dir/hello"},
		}}
		if err := Fetch(root, root, tool); err == nil || !strings.Contains(err.Error(), "checksum") {
			t.Errorf("%s: a wrong checksum gives %v", end, err)
		}
		if Fetched(root, tool) {
			t.Errorf("%s: a file with a wrong checksum was kept", end)
		}
		for platform, f := range tool.Files {
			f.SHA256 = fmt.Sprintf("%x", sha256.Sum256(data))
			tool.Files[platform] = f
		}
		if err := Fetch(root, root, tool); err != nil {
			t.Fatalf("%s: %v", end, err)
		}
		if path, version := Find(root, tool); version != "1.2.3" || path != filepath.Join(Bin(root), "hello-tool") {
			t.Errorf("%s: found %q %q", end, path, version)
		}
		if err := Remove(root, tool); err != nil || Fetched(root, tool) {
			t.Errorf("%s: still there, %v", end, err)
		}
	}
}

func TestHowACheckEnds(t *testing.T) {
	unit := t.TempDir()
	tools := `[{"name": "no-such-tool", "kind": "own", "min": "1.0", "page": "https://example.org", "ask": ["--version"]}]`
	if err := os.WriteFile(filepath.Join(unit, toolsFile), []byte(tools), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name  string
		check func(*C)
		want  int
		says  string
	}{
		{"good", func(c *C) { c.Expect(true, "a") }, Good, "ok       a"},
		{"later lines count too", func(c *C) { c.Expect(false, "a", "saw b"); c.Expect(true, "c") }, NotYet, "saw b"},
		{"must stops", func(c *C) { c.Must(false, "a"); c.Fail(io.EOF) }, NotYet, "not yet  a"},
		{"no tool", func(c *C) { c.Need("no-such-tool") }, NotRun, "not run, needs no-such-tool 1.0 or later"},
		{"broken", func(c *C) { c.Fail(io.EOF) }, Broken, "not your fault"},
		{"a code is a result", func(c *C) { c.Expect(c.Shell(c.Temp(), "echo x; exit 7") == Result{"x\n", 7}, "seven") }, Good, "ok"},
	} {
		var out bytes.Buffer
		c := &C{Root: unit, Unit: unit, Dir: unit, Out: &out}
		if got := Do(c, tt.check); got != tt.want || !strings.Contains(out.String(), tt.says) {
			t.Errorf("%s: status %d, want %d and %q in:\n%s", tt.name, got, tt.want, tt.says, out.String())
		}
		if c.temp != "" && exists(c.temp) {
			t.Errorf("%s: left %s behind", tt.name, c.temp)
		}
	}
}

func TestLinksAreRefused(t *testing.T) {
	tool := Tool{Name: "biome", Kind: "npm"}
	for _, linked := range []string{".tools", ".tools/bin", ".tools/npm", ".tools/npm/biome", ".tools/npm/biome/node_modules"} {
		root, elsewhere := t.TempDir(), t.TempDir()
		// Whichever folder the link stands for, there is something to lose in it.
		var kept []string
		for _, dir := range []string{"", "biome", "npm/biome", "node_modules", "biome/node_modules", "npm/biome/node_modules"} {
			file := filepath.Join(elsewhere, filepath.FromSlash(dir), "mine.txt")
			if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte("mine"), 0o644); err != nil {
				t.Fatal(err)
			}
			kept = append(kept, file)
		}
		link := filepath.Join(root, filepath.FromSlash(linked))
		if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(elsewhere, link); err != nil {
			t.Skip(err)
		}
		for name, err := range map[string]error{"Fetch": Fetch(root, root, tool), "Remove": Remove(root, tool)} {
			if err == nil || !strings.Contains(err.Error(), "link") {
				t.Errorf("%s with a link at %s: %v", name, linked, err)
			}
		}
		for _, file := range kept {
			if !exists(file) {
				t.Errorf("a link at %s: %s is gone", linked, file)
			}
		}
	}
}

// npmFolder is what npm ci leaves behind for a package with one program.
func npmFolder(t *testing.T, root string) {
	t.Helper()
	dir := npmDir(root, "hello-npm")
	for name, text := range map[string]string{
		"package.json":                         `{"devDependencies": {"@hello/npm": "1.2.3"}}`,
		"node_modules/@hello/npm/package.json": `{"bin": {"other": "no.js", "hello-npm": "./bin/run"}}`,
		"node_modules/@hello/npm/bin/run":      "console.log(\"hello 1.2.3\", process.argv.slice(2).join(\"|\"));\nprocess.exit(process.argv.length > 3 ? 7 : 0);\n",
		"node_modules/.bin/hello-npm":          "this one must not be started\n",
	} {
		file := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestProgramsFromNpm(t *testing.T) {
	for _, name := range []string{"node", "sh"} {
		if _, err := exec.LookPath(name); err != nil {
			t.Skip(err)
		}
	}
	root := filepath.Join(t.TempDir(), "a folder")
	npmFolder(t, root)
	if err := npmStarter(root, "hello-npm", true); err != nil {
		t.Fatal(err)
	}
	tool := Tool{Name: "hello-npm", Kind: "npm", Min: "1.2", Ask: []string{"--version"}}
	if path, version := Find(root, tool); version != "1.2.3" || path != filepath.Join(Bin(root), "hello-npm") {
		t.Errorf("found %q %q", path, version)
	}
	c := &C{Root: root, Unit: root, Dir: root, Out: t.Output()}
	Do(c, func(c *C) {
		if r := c.Run(root, "hello-npm", "a b", "c"); r != (Result{"hello 1.2.3 a b|c\n", 7}) {
			t.Errorf("Run: %+v", r)
		}
		if r := c.Shell(root, "hello-npm 'a b' c"); r != (Result{"hello 1.2.3 a b|c\n", 7}) {
			t.Errorf("Shell: %+v", r)
		}
	})
	if !Fetched(root, tool) || exists(filepath.Join(Bin(root), "hello-npm.exe")) {
		t.Error("it should count as fetched")
	}
	if err := Remove(root, tool); err != nil || Fetched(root, tool) || exists(filepath.Join(Bin(root), "hello-npm.cmd")) {
		t.Errorf("not everything is gone: %v", err)
	}
}

// On Windows a file has no mark for executable, and the hashes in the texts
// have to be right there too.
func TestSameHashesWithoutModes(t *testing.T) {
	var hashes []string
	for _, lost := range []bool{false, true} {
		dir := t.TempDir()
		r := NewRepo(dir)
		if lost {
			r.Git("config", "core.fileMode", "false")
		}
		old := modesLost
		modesLost = lost || old
		r.Script("scripts/a b", "#!/bin/sh\n")
		if lost {
			if err := os.Chmod(filepath.Join(dir, "scripts", "a b"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		r.Write("text.txt", "text\n")
		r.Commit("Ines", "2026-09-08", "One")
		modesLost = old
		if r.Err() != nil {
			t.Fatal(r.Err())
		}
		cmd := exec.Command("git", "ls-tree", "-r", "HEAD")
		cmd.Dir = dir
		out, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		hashes = append(hashes, string(out))
	}
	if hashes[0] != hashes[1] || !strings.Contains(hashes[0], "100755") {
		t.Errorf("with modes:\n%swithout:\n%s", hashes[0], hashes[1])
	}
}
