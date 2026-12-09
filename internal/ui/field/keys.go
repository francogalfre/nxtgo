package field

import (
	"bufio"
)

type keyKind int

const (
	keyRune keyKind = iota
	keyEnter
	keyBackspace
	keyDelete
	keyUp
	keyDown
	keyLeft
	keyRight
	keyHome
	keyEnd
	keyTab
	keyAbort
	keyOther
)

type key struct {
	kind keyKind
	char rune
}

const (
	escape    = 27
	ctrlC     = 3
	ctrlD     = 4
	ctrlA     = 1
	ctrlE     = 5
	delete127 = 127
	firstChar = 32
)

// readKey reads one key press; an input that ends counts as an abort.
func readKey(reader *bufio.Reader) key {
	char, _, err := reader.ReadRune()
	if err != nil {
		return key{kind: keyAbort}
	}

	switch char {
	case ctrlC, ctrlD:
		return key{kind: keyAbort}
	case '\r', '\n':
		return key{kind: keyEnter}
	case delete127, '\b':
		return key{kind: keyBackspace}
	case '\t':
		return key{kind: keyTab}
	case ctrlA:
		return key{kind: keyHome}
	case ctrlE:
		return key{kind: keyEnd}
	case escape:
		return readEscape(reader)
	}

	if char >= firstChar {
		return key{kind: keyRune, char: char}
	}

	return key{kind: keyOther}
}

// readEscape decodes the arrow, home, end and delete sequences; anything else is ignored.
func readEscape(reader *bufio.Reader) key {
	if reader.Buffered() == 0 {
		return key{kind: keyOther}
	}

	introducer, _, _ := reader.ReadRune()
	if introducer != '[' && introducer != 'O' {
		return key{kind: keyOther}
	}

	code, _, _ := reader.ReadRune()

	switch code {
	case 'A':
		return key{kind: keyUp}
	case 'B':
		return key{kind: keyDown}
	case 'C':
		return key{kind: keyRight}
	case 'D':
		return key{kind: keyLeft}
	case 'H':
		return key{kind: keyHome}
	case 'F':
		return key{kind: keyEnd}
	case '1', '3', '4', '7', '8':
		return numbered(reader, code)
	}

	return key{kind: keyOther}
}

// numbered handles sequences such as ESC [ 3 ~.
func numbered(reader *bufio.Reader, code rune) key {
	if tilde, _, err := reader.ReadRune(); err != nil || tilde != '~' {
		return key{kind: keyOther}
	}

	switch code {
	case '3':
		return key{kind: keyDelete}
	case '1', '7':
		return key{kind: keyHome}
	}

	return key{kind: keyEnd}
}
