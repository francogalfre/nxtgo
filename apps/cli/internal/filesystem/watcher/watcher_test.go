package watcher

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
)

func eventually(t *testing.T, what string, condition func() bool) {
	t.Helper()

	deadline := time.Now().Add(10 * time.Second)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}

		time.Sleep(10 * time.Millisecond)
	}
}

func TestRunRegeneratesOnGoChangesAndStopsOnCancel(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	routes := filepath.Join(root, "app")
	if err := os.Mkdir(routes, 0o750); err != nil {
		t.Fatal(err)
	}

	var runs atomic.Int32

	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan error, 1)

	go func() {
		finished <- Run(ctx, Options{
			Root:        root,
			Directories: func() []string { return []string{routes} },
			Regenerate:  func(context.Context) { runs.Add(1) },
		})
	}()

	eventually(t, "the first run", func() bool { return runs.Load() == 1 })

	write := func(path string) {
		if err := os.WriteFile(path, []byte("package app\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	// The folders are followed before the first run, so one write is enough.
	write(filepath.Join(routes, "route.go"))
	eventually(t, "a run after a Go change", func() bool { return runs.Load() >= 2 })

	before := runs.Load()

	write(filepath.Join(routes, "notes.txt"))
	time.Sleep(3 * debounce)

	if runs.Load() != before {
		t.Errorf("a .txt change triggered a run")
	}

	cancel()

	select {
	case err := <-finished:
		if err != nil {
			t.Errorf("Run returned %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not stop after cancel")
	}
}

func TestFollowKeepsWatchingAfterErrorsAndRegeneratesOnceOnOverflow(t *testing.T) {
	fsWatcher, err := fsnotify.NewWatcher()
	if err != nil {
		t.Fatal(err)
	}

	defer fsWatcher.Close()

	root := t.TempDir()
	var runs, warned atomic.Int32

	options := Options{
		Root:        root,
		Directories: func() []string { return nil },
		Regenerate:  func(context.Context) { runs.Add(1) },
		Warn:        func(error) { warned.Add(1) },
	}

	failures := make(chan error)
	events := make(chan fsnotify.Event)
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan struct{})

	go func() {
		follow(ctx, options, &registry{watcher: fsWatcher, root: root, directories: options.Directories}, events, failures)
		close(finished)
	}()

	failures <- errors.New("something broke")

	eventually(t, "a warning", func() bool { return warned.Load() == 1 })

	failures <- fsnotify.ErrEventOverflow

	failures <- fmt.Errorf("queue: %w", fsnotify.ErrEventOverflow)

	eventually(t, "a regeneration after the overflow", func() bool { return runs.Load() >= 1 })
	time.Sleep(3 * debounce)

	if runs.Load() != 1 || warned.Load() != 1 {
		t.Errorf("runs = %d, warnings = %d, want one regeneration and one warning", runs.Load(), warned.Load())
	}

	events <- fsnotify.Event{Name: filepath.Join(root, "route.go"), Op: fsnotify.Write}

	eventually(t, "a run after an event, so watching continued", func() bool { return runs.Load() == 2 })

	cancel()
	<-finished
}

func TestRemovedWatchedFolderRegenerates(t *testing.T) {
	root := t.TempDir()
	folder := filepath.Join(root, "app", "gone")
	registry := &registry{followed: map[string]bool{folder: true}}

	if !registry.forget(fsnotify.Event{Name: folder, Op: fsnotify.Remove}) {
		t.Error("removing a followed folder was not reported")
	}

	if registry.forget(fsnotify.Event{Name: filepath.Join(root, "other"), Op: fsnotify.Remove}) {
		t.Error("removing an unknown path was reported")
	}
}
