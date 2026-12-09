package packagejson

import "bytes"

const defaultUnit = "  "

// detectUnit returns the first indentation step found in the document.
func detectUnit(document []byte) string {
	lines := bytes.Split(document, []byte("\n"))

	for _, line := range lines[1:] {
		trimmed := bytes.TrimLeft(line, " \t")
		indent := line[:len(line)-len(trimmed)]

		if len(indent) > 0 && len(trimmed) > 0 && trimmed[0] == '"' {
			return string(indent)
		}
	}

	return defaultUnit
}

func detectNewline(document []byte) string {
	if bytes.Contains(document, []byte("\r\n")) {
		return "\r\n"
	}

	return "\n"
}
