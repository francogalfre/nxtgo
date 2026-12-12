// Package watcher reruns a function whenever Go sources, go.mod or package.json change.
package watcher

import (
	"context"
	"errors"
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
	// Warn shows a watcher error that is not an overflow; watching goes on.
	Warn func(err error)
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

	follow(ctx, options, registry, watcher.Events, watcher.Errors)

	return nil
}

// follow reacts to events until the context ends. An overflow lost events, so it schedules a full regeneration.
func follow(ctx context.Context, options Options, registry *registry, events <-chan fsnotify.Event, failures <-chan error) {
	var pause debouncer

	for {
		select {
		case <-ctx.Done():
			return
		case err := <-failures:
			if errors.Is(err, fsnotify.ErrEventOverflow) {
				pause.restart()
			} else if options.Warn != nil {
				options.Warn(fmt.Errorf("watch files: %w", err))
			}
		case event := <-events:
			removedFolder := registry.forget(event)

			if removedFolder || relevant(options.Root, event) {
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
