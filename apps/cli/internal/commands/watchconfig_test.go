package commands

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/configuration"
	"github.com/francogalfre/nxtgo/internal/terminal"
)

const savedKey = `{"name":"watched","nxtgo":{"out":"%s"}}`

func watchProject(t *testing.T, overrides configuration.Overrides) *lockedBuffer {
	t.Helper()

	output := &lockedBuffer{}
	env := environment{standardOutput: output, theme: terminal.Plain}
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan error, 1)
	settings := configuration.Merge(configuration.Defaults(), overrides)

	go func() { finished <- watchGenerated(ctx, settings, overrides, env) }()

	t.Cleanup(func() { stopWatcher(t, cancel, finished) })

	return output
}

func writeKey(t *testing.T, out string) {
	t.Helper()

	writeProjectFile(t, "package.json", strings.Replace(savedKey, "%s", out, 1))
}

func TestWatchReadsTheKeyAgainWhenPackageJSONChanges(t *testing.T) {
	project := t.TempDir()
	copyExampleApp(t, project)
	t.Chdir(project)
	writeKey(t, "first")

	output := watchProject(t, configuration.Overrides{})
	eventually(t, "the first generation", func() bool { return fileContains(filepath.Join("first", "api.ts"), "CreateNoteRequest") })

	writeKey(t, "second")
	eventually(t, "the new output folder", func() bool { return fileContains(filepath.Join("second", "api.ts"), "CreateNoteRequest") })

	writeProjectFile(t, "package.json", "{ broken")
	eventually(t, "the package.json error", func() bool { return strings.Contains(output.String(), "parse package.json") })

	writeKey(t, "third")
	eventually(t, "the recovery", func() bool { return fileContains(filepath.Join("third", "api.ts"), "CreateNoteRequest") })
}

func TestWatchKeepsFlagsOverTheKey(t *testing.T) {
	project := t.TempDir()
	copyExampleApp(t, project)
	t.Chdir(project)
	writeKey(t, "first")

	output := watchProject(t, configuration.Overrides{Out: "flagged"})
	eventually(t, "the first generation", func() bool { return fileContains(filepath.Join("flagged", "api.ts"), "CreateNoteRequest") })

	writeKey(t, "second")
	eventually(t, "the run after the key change", func() bool { return changeLine("nothing changed").MatchString(output.String()) })

	if fileContains(filepath.Join("second", "api.ts"), "CreateNoteRequest") {
		t.Error("the key overrode --out")
	}
}
