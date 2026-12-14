package commands

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestFoundCountsARouteExcludedByBuildConstraints(t *testing.T) {
	project := t.TempDir()
	copyExampleApp(t, project)
	t.Chdir(project)

	writeProjectFile(t, filepath.Join("app", "api", "excluded", "route.go"), "//go:build never\n\npackage route\n")

	var before, after bytes.Buffer
	if code := Run([]string{"--yes"}, &after, &after, "1.2.3"); code != exitSuccess {
		t.Fatalf("exit code = %d: %s", code, after.String())
	}

	if err := os.RemoveAll(filepath.Join("app", "api", "excluded")); err != nil {
		t.Fatal(err)
	}

	Run([]string{"--yes"}, &before, &before, "1.2.3")

	without, with := foundRoutes(t, before.String()), foundRoutes(t, after.String())
	if with != without+1 {
		t.Errorf("found = %d with the excluded route and %d without", with, without)
	}
}

func foundRoutes(t *testing.T, output string) int {
	t.Helper()

	_, rest, found := strings.Cut(output, "Found ")
	number, _, _ := strings.Cut(rest, " ")

	count, err := strconv.Atoi(number)
	if !found || err != nil {
		t.Fatalf("no found line in %q", output)
	}

	return count
}
