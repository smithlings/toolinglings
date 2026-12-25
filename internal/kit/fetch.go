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

// noLinks refuses folders that lead to another place. npm ci empties
// node_modules, and Remove deletes a folder, so both would do it over there.
func noLinks(root string, t Tool) error {
	dirs := []string{filepath.Join(root, toolsDir), Bin(root)}
	if t.Kind == "npm" {
		dir := npmDir(root, t.Name)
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
	if t.Kind == "npm" {
		// npm can have stopped halfway, before there was a file in bin.
		return exists(filepath.Join(Bin(root), t.Name)) || exists(npmDir(root, t.Name))
	}
	return exists(filepath.Join(Bin(root), program(t.Name)))
}

// Remove deletes what Fetch has put there, and nothing else.
func Remove(root string, t Tool) error {
	if err := noLinks(root, t); err != nil {
		return err
	}
	files := []string{program(t.Name)}
	if t.Kind == "npm" {
		files = []string{t.Name, t.Name + ".cmd"}
	}
	var all error
	for _, name := range files {
		if err := os.Remove(filepath.Join(Bin(root), name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			all = errors.Join(all, err)
		}
	}
	if t.Kind == "npm" {
		all = errors.Join(all, os.RemoveAll(npmDir(root, t.Name)))
	}
	return all
}
