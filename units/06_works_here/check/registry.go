package main

import (
	"bufio"
	"embed"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"

	"github.com/smithlings/toolinglings/internal/kit"
)

//go:embed newer
var newer embed.FS

// registry starts the unit's own small registry on a free port. With tomorrow,
// it also has versions that came out in the meantime. stop ends it.
func registry(c *kit.C, node string, tomorrow bool) (address string, stop func()) {
	dir := filepath.Join(c.Temp(), "registry")
	c.Fail(kit.CopyDir(dir, filepath.Join(c.Unit, "practice", "registry")))
	if tomorrow {
		files, err := newer.ReadDir("newer")
		c.Fail(err)
		for _, f := range files {
			data, err := newer.ReadFile("newer/" + f.Name())
			c.Fail(err)
			c.Fail(os.WriteFile(filepath.Join(dir, f.Name()), data, 0o644))
		}
	}
	cmd := exec.Command(node, "server.js", "0")
	cmd.Dir = dir
	out, err := cmd.StdoutPipe()
	c.Fail(err)
	c.Fail(cmd.Start())
	stop = func() {
		cmd.Process.Kill()
		cmd.Wait()
	}
	line, _ := bufio.NewReader(out).ReadString('\n')
	address = regexp.MustCompile(`http://127\.0\.0\.1:\d+`).FindString(line)
	if address == "" {
		stop()
		c.Fail(errors.New("the registry of the unit did not start"))
	}
	return address, stop
}
