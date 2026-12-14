package commands

import (
	"bytes"
	"strings"
	"testing"
)

func TestUnknownKeyFieldsAreReportedByRunAndCheck(t *testing.T) {
	project := t.TempDir()
	copyExampleApp(t, project)
	t.Chdir(project)
	writeProjectFile(t, "package.json", `{"name":"typo","nxtgo":{"ouut":"elsewhere"}}`)

	for _, arguments := range [][]string{{"--yes"}, {"--check"}} {
		var output bytes.Buffer
		if code := Run(arguments, &output, &output, "1.2.3"); code != exitSuccess {
			t.Fatalf("%v exit code = %d: %s", arguments, code, output.String())
		}

		if !strings.Contains(output.String(), `"ouut"`) {
			t.Errorf("%v does not warn about ouut: %s", arguments, output.String())
		}
	}
}
