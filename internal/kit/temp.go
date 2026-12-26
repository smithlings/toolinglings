package kit

import (
	"os"
	"sync"
	"sync/atomic"
	"time"
)

// temps are the folders to delete when the program is stopped in the middle.
var temps struct {
	sync.Mutex
	dirs map[string]bool
}

// makeTemp is os.MkdirTemp for a folder that CleanUp knows about. remove
// deletes it at the normal end.
func makeTemp(parent, pattern string) (dir string, remove func() error, err error) {
	temps.Lock()
	defer temps.Unlock()
	if dir, err = os.MkdirTemp(parent, pattern); err != nil {
		return "", nil, err
	}
	if temps.dirs == nil {
		temps.dirs = map[string]bool{}
	}
	temps.dirs[dir] = true
	return dir, func() error {
		temps.Lock()
		defer temps.Unlock()
		delete(temps.dirs, dir)
		return os.RemoveAll(dir)
	}, nil
}

// working is held while a check runs a command or copies files.
var (
	working  sync.Mutex
	stopping atomic.Bool
)

// work does one step of a check. When the program is being stopped, it does
// not come back, so that no half result is taken for a real one.
func work(step func()) {
	working.Lock()
	if !stopping.Load() {
		step()
	}
	working.Unlock()
	if stopping.Load() {
		select {}
	}
}

// stopWork lets the step that is running come to its end, for some seconds.
func stopWork() {
	stopping.Store(true)
	for range 50 {
		if working.TryLock() {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// CleanUp deletes what is left. After it, the program has to end.
func CleanUp() {
	temps.Lock()
	for dir := range temps.dirs {
		// A command may still be writing there, so a second try can help.
		if os.RemoveAll(dir) != nil {
			os.RemoveAll(dir)
		}
	}
}
