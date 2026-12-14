package commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/francogalfre/nxtgo/internal/configuration/packagejson"
)

func movedRoutesProject(t *testing.T) {
	t.Helper()

	project := t.TempDir()
	copyExampleApp(t, project)
	t.Chdir(project)

	if err := os.Mkdir("x", 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.Rename("app", filepath.Join("x", "app")); err != nil {
		t.Fatal(err)
	}
}

func TestSavedFlagsKeepTheFoldersUsedWithoutAKey(t *testing.T) {
	movedRoutesProject(t)

	runInProject(t, "--yes", "--in", "x/app", "--out", "generated", "--zod")

	saved, _, err := packagejson.Read(".")
	if err != nil || saved.In != "x/app" || saved.Out != "generated" || !saved.Zod {
		t.Fatalf("saved = %+v, err = %v; want the folders that were used", saved, err)
	}

	runInProject(t, "--yes")
}

func TestSavedFlagsUpdateExplicitFoldersOfAnExistingKey(t *testing.T) {
	movedRoutesProject(t)
	writeProjectFile(t, "package.json", `{"nxtgo":{"in":"app","out":"old"}}`)

	runInProject(t, "--yes", "--in", "x/app", "--out", "generated", "--zod")
	runInProject(t, "--yes")

	saved, _, err := packagejson.Read(".")
	if err != nil || saved.In != "x/app" || saved.Out != "generated" {
		t.Fatalf("saved = %+v, err = %v; want the explicit folders", saved, err)
	}
}
