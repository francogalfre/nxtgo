package commands

import "context"

// runInMemory runs every stage up to the rendered tree and writes nothing.
func (run *pipeline) runInMemory(ctx context.Context) error {
	if _, err := run.find(); err != nil {
		return err
	}

	if _, err := run.typeCheck(ctx); err != nil {
		return err
	}

	if _, err := run.analyze(); err != nil {
		return err
	}

	run.build()

	return nil
}
