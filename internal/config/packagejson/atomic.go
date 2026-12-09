package packagejson

import (
	"fmt"
	"os"
	"path/filepath"
)

// writeAtomically replaces the file through a temp file in the same folder, keeping its permissions.
func writeAtomically(path string, content []byte) error {
	target, err := filepath.EvalSymlinks(path)
	if err != nil {
		return fmt.Errorf("resolve %s: %w", path, err)
	}

	info, err := os.Stat(target)
	if err != nil {
		return fmt.Errorf("stat %s: %w", target, err)
	}

	temporary, err := os.CreateTemp(filepath.Dir(target), ".package.json-*")
	if err != nil {
		return fmt.Errorf("write %s: %w", target, err)
	}

	defer func() { _ = os.Remove(temporary.Name()) }() // already gone after a successful rename

	if err := fillTemporary(temporary, content, info.Mode().Perm()); err != nil {
		return fmt.Errorf("write %s: %w", target, err)
	}

	if err := os.Rename(temporary.Name(), target); err != nil {
		return fmt.Errorf("replace %s: %w", target, err)
	}

	return nil
}

func fillTemporary(temporary *os.File, content []byte, permissions os.FileMode) error {
	if _, err := temporary.Write(content); err != nil {
		_ = temporary.Close() // the write error is the one worth reporting

		return err
	}

	if err := temporary.Chmod(permissions); err != nil {
		_ = temporary.Close() // the chmod error is the one worth reporting

		return err
	}

	return temporary.Close()
}
