package commands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/configuration"
)

func TestWatchAnnouncesTheNewRoutesFolder(t *testing.T) {
	project := t.TempDir()
	copyExampleApp(t, project)
	t.Chdir(project)
	writeKey(t, "first")

	output := watchProject(t, configuration.Overrides{})
	eventually(t, "the first generation", func() bool { return fileContains(filepath.Join("first", "api.ts"), "CreateNoteRequest") })

	if err := os.CopyFS(filepath.Join("src", "app"), os.DirFS("app")); err != nil {
		t.Fatal(err)
	}

	writeProjectFile(t, "package.json", `{"name":"watched","nxtgo":{"in":"src/app","out":"first"}}`)
	eventually(t, "the new header", func() bool { return strings.Contains(output.String(), "Watching src/app") })
}
