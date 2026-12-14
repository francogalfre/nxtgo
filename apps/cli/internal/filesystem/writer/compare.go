package writer

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// Reasons a file differs from what nxtgo would write.
const (
	Changed = "changed"
	Missing = "missing"
	Stale   = "stale"
)

// Difference is one file that is not what nxtgo would produce.
type Difference struct {
	Path   string
	Reason string
}

// Compare lists the differences between the tree and the output folder, sorted by path, and writes nothing.
func Compare(outputDirectory string, files map[string][]byte) ([]Difference, error) {
	if err := refuseHandwritten(outputDirectory, files); err != nil {
		return nil, err
	}

	var differences []Difference

	for path, content := range files {
		target := filepath.Join(outputDirectory, filepath.FromSlash(path))

		//nolint:gosec // the path is the output folder the user chose
		existing, err := os.ReadFile(target)
		if os.IsNotExist(err) {
			differences = append(differences, Difference{Path: path, Reason: Missing})

			continue
		}

		if err != nil {
			return nil, fmt.Errorf("read %s: %w", target, err)
		}

		// Git on Windows may check files out with CRLF.
		if !bytes.Equal(bytes.ReplaceAll(existing, []byte("\r\n"), []byte("\n")), content) {
			differences = append(differences, Difference{Path: path, Reason: Changed})
		}
	}

	stale, err := stalePaths(outputDirectory, files)
	if err != nil {
		return nil, err
	}

	for _, path := range stale {
		differences = append(differences, Difference{Path: path, Reason: Stale})
	}

	sort.Slice(differences, func(first, second int) bool { return differences[first].Path < differences[second].Path })

	return differences, nil
}
