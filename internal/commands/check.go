package commands

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/francogalfre/nxtgo/internal/configuration"
	"github.com/francogalfre/nxtgo/internal/filesystem/writer"
)

var errOutOfDate = errors.New("generated types are out of date, run nxtgo to update the types")

// check compares the tree nxtgo would write with the output folder and writes nothing.
func check(ctx context.Context, settings configuration.Config, env environment) error {
	run := &pipeline{settings: settings}
	if err := run.runInMemory(ctx); err != nil {
		return err
	}

	differences, err := writer.Compare(settings.Out, run.result.Files)
	if err != nil {
		return err
	}

	if len(differences) == 0 {
		_, err = fmt.Fprintf(env.standardOutput, "%s Types in %s are up to date\n", env.theme.Accent("✓"), settings.Out)

		return err
	}

	for _, difference := range differences {
		path := filepath.ToSlash(filepath.Join(settings.Out, filepath.FromSlash(difference.Path)))
		fmt.Fprintf(env.standardOutput, "  %-9s%s\n", difference.Reason, path)
	}

	return errOutOfDate
}
