package kit

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
)

const (
	practiceDir = "practice"
	buildDir    = "build"
	checkDir    = "check"
)

// AllTracks are the folders in practice/ that make a unit a unit with tracks.
var AllTracks = []string{"go", "typescript", "python"}

// Tracks returns the tracks of a unit, or none.
func Tracks(unitDir string) []string {
	return slices.DeleteFunc(slices.Clone(AllTracks), func(track string) bool {
		return !exists(filepath.Join(unitDir, practiceDir, track))
	})
}

// HasWork says whether the learner gets files of their own in this unit.
func HasWork(unitDir string) bool {
	return exists(filepath.Join(unitDir, practiceDir)) || exists(filepath.Join(unitDir, buildDir))
}

// HasCheck says whether the unit has a check program.
func HasCheck(unitDir string) bool { return exists(filepath.Join(unitDir, checkDir)) }

// MakeWork puts the unit's practice files into target, which must not be
// there. A stop halfway leaves nothing with that name.
func MakeWork(root, unitDir, target string) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	temp, remove, err := makeTemp(filepath.Dir(target), ".new-")
	if err != nil {
		return err
	}
	defer remove()
	whole := filepath.Join(temp, "work")
	if err := os.Mkdir(whole, 0o755); err != nil {
		return err
	}
	if practice := filepath.Join(unitDir, practiceDir); exists(practice) {
		if err := CopyDir(whole, practice); err != nil {
			return err
		}
	}
	if exists(filepath.Join(unitDir, buildDir)) {
		program, err := compile(root, unitDir, buildDir, temp)
		if err != nil {
			return err
		}
		if out, err := exec.Command(program, whole).CombinedOutput(); err != nil {
			return fmt.Errorf("the files for this unit could not be made: %w\n%s", err, out)
		}
	}
	return os.Rename(whole, target)
}

// compile builds one of the unit's programs, because "go run" would hide the
// code with which it ends.
func compile(root, unitDir, name, temp string) (string, error) {
	rel, err := filepath.Rel(root, unitDir)
	if err != nil {
		return "", err
	}
	file := filepath.Join(temp, program("run-"+name))
	if file, err = filepath.Abs(file); err != nil {
		return "", err
	}
	cmd := exec.Command("go", "build", "-o", file, "./"+filepath.ToSlash(filepath.Join(rel, name)))
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build: %w\n%s", err, out)
	}
	return file, nil
}

// RunCheck runs the unit's check on work and returns how it ended.
func RunCheck(root, unitDir, work, track string, out *os.File) (int, error) {
	temp, remove, err := makeTemp("", "toolinglings-check-")
	if err != nil {
		return Broken, err
	}
	defer remove()
	program, err := compile(root, unitDir, checkDir, temp)
	if err != nil {
		return Broken, err
	}
	cmd := exec.Command(program, root, work, track)
	cmd.Stdout, cmd.Stderr = out, out
	var exit *exec.ExitError
	if err := cmd.Run(); errors.As(err, &exit) {
		return exit.ExitCode(), nil
	} else if err != nil {
		return Broken, err
	}
	return Good, nil
}
