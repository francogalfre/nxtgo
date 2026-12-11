// Package watcher reruns a function whenever Go sources, go.mod or package.json change.
package watcher

import (
	"context"
	"fmt"
	"time"

	"github.com/fsnotify/fsnotify"
)

const debounce = 150 * time.Millisecond

// Options say what to watch and what to run.
type Options struct {
	// Root is the absolute project folder; go.mod and package.json are watched there.
	Root string
	// Directories returns the absolute folders that hold Go sources; it is asked again after every run.
	Directories func() []string
	Regenerate  func(ctx context.Context)
}

// Run regenerates once, then after every burst of relevant changes, until the context ends.
func Run(ctx context.Context, options Options) error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("start the file watcher: %w", err)
	}

	defer watcher.Close()

	registry := &registry{watcher: watcher, root: options.Root, directories: options.Directories}

	registry.sync()
	options.Regenerate(ctx)
	registry.sync()

	var pause debouncer

	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-watcher.Errors:
			return fmt.Errorf("watch files: %w", err)
		case event := <-watcher.Events:
			registry.forget(event)

			if relevant(options.Root, event) {
				pause.restart()
			}
		case <-pause.elapsed():
			pause.clear()
			registry.sync()
			options.Regenerate(ctx)
			registry.sync()
		}
	}
}
