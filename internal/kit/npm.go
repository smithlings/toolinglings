package kit

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// npm puts three files for each program into node_modules/.bin on Windows, and
// none of them is a program that Windows itself can start. So here a program
// from npm is always started as "node FILE", on every system.

func npmDir(root, name string) string { return filepath.Join(root, toolsDir, "npm", name) }

// npmScript returns the JavaScript file of a program that setup has installed
// with npm, or "".
func npmScript(root, name string) string {
	var installed struct {
		Dependencies map[string]string `json:"dependencies"`
		Dev          map[string]string `json:"devDependencies"`
	}
	dir := npmDir(root, name)
	if readJSON(filepath.Join(dir, "package.json"), &installed) != nil {
		return ""
	}
	for _, all := range []map[string]string{installed.Dependencies, installed.Dev} {
		for dependency := range all {
			from := filepath.Join(dir, "node_modules", filepath.FromSlash(dependency))
			var about struct {
				Bin any `json:"bin"`
			}
			if readJSON(filepath.Join(from, "package.json"), &about) != nil {
				continue
			}
			// "bin" is one file, or a list of names with a file for each.
			file, _ := about.Bin.(string)
			if names, ok := about.Bin.(map[string]any); ok {
				file, _ = names[name].(string)
			} else if filepath.Base(from) != name {
				file = ""
			}
			if file != "" && exists(filepath.Join(from, filepath.FromSlash(file))) {
				return filepath.Join(from, filepath.FromSlash(file))
			}
		}
	}
	return ""
}

func readJSON(file string, into any) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, into)
}

// fetchNpm installs from the unit's lockfile, which holds the checksums. No
// package may run a script of its own while it is installed.
func fetchNpm(root, unitDir string, t Tool) error {
	npm, err := exec.LookPath("npm")
	if err != nil {
		return errors.New("this needs Node with npm, see https://nodejs.org")
	}
	// npm runs in this folder, so a relative path would mean another one there.
	dir, err := filepath.Abs(npmDir(root, t.Name))
	if err != nil {
		return err
	}
	for _, name := range []string{"package.json", "package-lock.json"} {
		data, err := os.ReadFile(filepath.Join(unitDir, t.Folder, name))
		if err != nil {
			return err
		}
		if err := errors.Join(os.MkdirAll(dir, 0o755), os.WriteFile(filepath.Join(dir, name), data, 0o644)); err != nil {
			return err
		}
	}
	cmd := exec.Command(npm, "ci", "--prefix", dir, "--ignore-scripts", "--no-audit", "--no-fund")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("npm ci: %w\n%s", err, out)
	}
	return npmStarter(root, t.Name, runtime.GOOS == "windows")
}

// npmStarter writes the file that is found when somebody types the name of the
// program in a shell: one for sh, and for cmd and PowerShell another one.
func npmStarter(root, name string, windows bool) error {
	script := npmScript(root, name)
	if script == "" {
		return fmt.Errorf("the package has no program called %s", name)
	}
	rel, err := filepath.Rel(Bin(root), script)
	if err != nil {
		return err
	}
	if windows {
		if err := install(filepath.Join(Bin(root), name+".cmd"), []byte("@node \"%~dp0"+filepath.FromSlash(rel)+"\" %*\r\n")); err != nil {
			return err
		}
	}
	return install(filepath.Join(Bin(root), name), []byte("#!/bin/sh\nexec node \"$(dirname \"$0\")/"+filepath.ToSlash(rel)+"\" \"$@\"\n"))
}
