package commands

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/francogalfre/nxtgo/internal/configuration"
	"github.com/francogalfre/nxtgo/internal/terminal"
)

// lockedBuffer lets the test read what the watcher goroutine prints.
type lockedBuffer struct {
	mutex  sync.Mutex
	buffer bytes.Buffer
}

func (locked *lockedBuffer) Write(content []byte) (int, error) {
	locked.mutex.Lock()
	defer locked.mutex.Unlock()

	return locked.buffer.Write(content)
}

func (locked *lockedBuffer) String() string {
	locked.mutex.Lock()
	defer locked.mutex.Unlock()

	return locked.buffer.String()
}

// changeLine matches a watch line with a local time prefix that reports the given outcome.
func changeLine(outcome string) *regexp.Regexp {
	return regexp.MustCompile(`(?m)^\s*\d{2}:\d{2}:\d{2} .*` + regexp.QuoteMeta(outcome) + ` in \d+\.\d`)
}

func eventually(t *testing.T, what string, condition func() bool) {
	t.Helper()

	deadline := time.Now().Add(30 * time.Second)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}

		time.Sleep(20 * time.Millisecond)
	}
}

func fileContains(path, text string) bool {
	content, err := os.ReadFile(path)

	return err == nil && strings.Contains(string(content), text)
}

// startWatching copies the example app and watches it; the returned stop ends the watcher and waits for it.
func startWatching(t *testing.T) (output *lockedBuffer, stop func()) {
	t.Helper()

	project := t.TempDir()
	copyExampleApp(t, project)
	t.Chdir(project)

	output = &lockedBuffer{}
	env := environment{standardOutput: output, theme: terminal.Plain}
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan error, 1)

	go func() { finished <- watchGenerated(ctx, configuration.Defaults(), configuration.Overrides{}, env) }()

	var once sync.Once

	stop = func() {
		once.Do(func() { stopWatcher(t, cancel, finished) })
	}

	t.Cleanup(stop)

	return output, stop
}

func stopWatcher(t *testing.T, cancel context.CancelFunc, finished <-chan error) {
	t.Helper()
	cancel()

	select {
	case err := <-finished:
		if err != nil {
			t.Errorf("watch returned %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Error("watch did not stop after cancel")
	}
}

func TestWatchRegeneratesWhenARouteChanges(t *testing.T) {
	output, stop := startWatching(t)
	generated := filepath.Join("types", "go", "api.ts")

	eventually(t, "the first generation", func() bool { return fileContains(generated, "CreateNoteRequest") })

	route := filepath.Join("app", "api", "notes", "route.go")

	source, err := os.ReadFile(route)
	if err != nil {
		t.Fatal(err)
	}

	edited := strings.Replace(string(source), "Body   string        `json:\"body,omitempty\"`", "Body   string        `json:\"body,omitempty\"`\n\tPriorityLevel int `json:\"priorityLevel\"`", 1)
	writeProjectFile(t, route, edited)

	eventually(t, "the regenerated type", func() bool { return fileContains(generated, "priorityLevel") })
	eventually(t, "the timed line with one changed file", func() bool { return changeLine("regenerated 1 file").MatchString(output.String()) })

	writeProjectFile(t, route, edited)
	eventually(t, "the timed line with nothing changed", func() bool { return changeLine("nothing changed").MatchString(output.String()) })
	stop()
}

func TestWatchKeepsRunningAfterATypeError(t *testing.T) {
	output, stop := startWatching(t)
	generated := filepath.Join("types", "go", "api.ts")

	eventually(t, "the first generation", func() bool { return fileContains(generated, "CreateNoteRequest") })

	route := filepath.Join("app", "api", "notes", "route.go")

	source, err := os.ReadFile(route)
	if err != nil {
		t.Fatal(err)
	}

	writeProjectFile(t, route, string(source)+"\nvar brokenValue int = \"text\"\n")
	eventually(t, "the skipped route warning", func() bool { return strings.Contains(output.String(), "route skipped") })

	writeProjectFile(t, route, strings.Replace(string(source), "Body   string", "AfterFix string `json:\"afterFix\"`\n\tBody   string", 1))
	eventually(t, "the regeneration after the fix", func() bool { return fileContains(generated, "afterFix") })
	stop()
}
