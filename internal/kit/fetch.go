package kit

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const largest = 300 << 20 // no tool here comes near this size

// Fetch puts a tool into .tools and changes nothing outside of it. A download
// whose checksum differs is thrown away before anything is unpacked or run.
func Fetch(root, unitDir string, t Tool) error {
	if err := noLinks(root, t); err != nil {
		return err
	}
	if t.Kind == "npm" {
		return fetchNpm(root, unitDir, t)
	}
	platform := runtime.GOOS + "/" + runtime.GOARCH
	f, ok := t.Files[platform]
	if !ok {
		return fmt.Errorf("we have no %s for %s. See %s", t.Name, platform, t.Page)
	}
	data, err := download(f.URL)
	if err != nil {
		return err
	}
	if sum := sha256.Sum256(data); hex.EncodeToString(sum[:]) != f.SHA256 {
		return fmt.Errorf("%s has the checksum %x, and we expected %s. It was not kept", f.URL, sum, f.SHA256)
	}
	if data, err = unpack(f, data); err != nil {
		return fmt.Errorf("%s: %w", f.URL, err)
	}
	return install(filepath.Join(Bin(root), program(t.Name)), data)
}

func download(url string) ([]byte, error) {
	client := &http.Client{Timeout: 10 * time.Minute}
	res, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s answers %s", url, res.Status)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, largest+1))
	if err == nil && len(data) > largest {
		err = fmt.Errorf("%s is larger than expected", url)
	}
	return data, err
}

// unpack returns the program: data itself, or the one file named f.Path.
func unpack(f File, data []byte) ([]byte, error) {
	switch {
	case strings.HasSuffix(f.URL, ".tar.gz") || strings.HasSuffix(f.URL, ".tgz"):
		unzipped, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		for files := tar.NewReader(unzipped); ; {
			header, err := files.Next()
			if err == io.EOF {
				return nil, fmt.Errorf("there is no %s in it", f.Path)
			}
			if err != nil {
				return nil, err
			}
			if strings.TrimPrefix(header.Name, "./") == f.Path {
				return io.ReadAll(io.LimitReader(files, largest))
			}
		}
	case strings.HasSuffix(f.URL, ".zip"):
		files, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return nil, err
		}
		file, err := files.Open(f.Path)
		if err != nil {
			return nil, err
		}
		defer file.Close()
		return io.ReadAll(io.LimitReader(file, largest))
	}
	return data, nil
}

func install(file string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	whole := file + ".part"
	if err := os.WriteFile(whole, data, 0o755); err != nil {
		return errors.Join(err, os.Remove(whole))
	}
	return os.Rename(whole, file)
}

func npmDir(root string, t Tool) string { return filepath.Join(root, toolsDir, "npm", t.Name) }

// fetchNpm installs from the unit's lockfile, which holds the checksums. No
// package may run a script of its own while it is installed.
func fetchNpm(root, unitDir string, t Tool) error {
	npm, err := exec.LookPath("npm")
	if err != nil {
		return errors.New("this needs Node with npm, see https://nodejs.org")
	}
	// npm runs in this folder, so a relative path would mean another one there.
	dir, err := filepath.Abs(npmDir(root, t))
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
	link := filepath.Join(Bin(root), t.Name)
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		return err
	}
	if err := os.Remove(link); err != nil && !os.IsNotExist(err) {
		return err
	}
	return os.Symlink(filepath.Join("..", "npm", t.Name, "node_modules", ".bin", t.Name), link)
}

// noLinks refuses folders that lead to another place. npm ci empties
// node_modules, and Remove deletes a folder, so both would do it over there.
func noLinks(root string, t Tool) error {
	dirs := []string{filepath.Join(root, toolsDir), Bin(root)}
	if t.Kind == "npm" {
		dir := npmDir(root, t)
		dirs = append(dirs, filepath.Dir(dir), dir, filepath.Join(dir, "node_modules"))
	}
	for _, dir := range dirs {
		info, err := os.Lstat(dir)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		// Windows calls some of its links irregular.
		if info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 || !info.IsDir() {
			return fmt.Errorf("%s is not a folder of its own but a link or a file. Nothing was changed. Please move it away first", dir)
		}
	}
	return nil
}

// Fetched says whether setup has put this tool into .tools.
func Fetched(root string, t Tool) bool {
	_, err := os.Lstat(filepath.Join(Bin(root), program(t.Name)))
	// npm can have stopped halfway, before there was a link.
	return err == nil || t.Kind == "npm" && exists(npmDir(root, t))
}

// Remove deletes what Fetch has put there, and nothing else.
func Remove(root string, t Tool) error {
	if err := noLinks(root, t); err != nil {
		return err
	}
	err := os.Remove(filepath.Join(Bin(root), program(t.Name)))
	if errors.Is(err, fs.ErrNotExist) {
		err = nil
	}
	if t.Kind == "npm" {
		err = errors.Join(err, os.RemoveAll(npmDir(root, t)))
	}
	return err
}
