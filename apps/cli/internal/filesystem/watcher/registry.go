package watcher

import (
	"os"
	"path/filepath"

	"github.com/fsnotify/fsnotify"
)

// registry remembers which folders the watcher already follows.
type registry struct {
	watcher     *fsnotify.Watcher
	root        string
	directories func() []string
	followed    map[string]bool
}

func (registry *registry) sync() {
	if registry.followed == nil {
		registry.followed = map[string]bool{}
	}

	for _, directory := range append([]string{registry.root}, registry.directories()...) {
		if registry.followed[directory] {
			continue
		}

		// A folder that vanished between the walk and now is simply not followed.
		if registry.watcher.Add(directory) == nil {
			registry.followed[directory] = true
		}
	}
}

// forget drops a removed folder so it is followed again if it comes back, and says whether it was followed.
func (registry *registry) forget(event fsnotify.Event) bool {
	if !event.Has(fsnotify.Remove) && !event.Has(fsnotify.Rename) {
		return false
	}

	name := filepath.Clean(event.Name)
	wasFollowed := registry.followed[name]
	delete(registry.followed, name)

	return wasFollowed
}

func relevant(root string, event fsnotify.Event) bool {
	if event.Op == fsnotify.Chmod {
		return false
	}

	name := filepath.Clean(event.Name)

	switch {
	case filepath.Ext(name) == ".go":
		return true
	case filepath.Dir(name) == root:
		return filepath.Base(name) == "go.mod" || filepath.Base(name) == "package.json"
	case event.Has(fsnotify.Create):
		info, err := os.Stat(name)

		return err == nil && info.IsDir()
	}

	return false
}
