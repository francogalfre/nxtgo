package convert

import "github.com/francogalfre/nxtgo/internal/semantics"

// event is a warning, or the moment a declaration was reached, whose own warnings replay there.
type event struct {
	warning     semantics.Warning
	declaration semantics.Key
	reached     bool
}

func (converter *Converter) warn(warning semantics.Warning) {
	*converter.log = append(*converter.log, event{warning: warning})
}

func (converter *Converter) reach(key semantics.Key) {
	*converter.log = append(*converter.log, event{declaration: key, reached: true})
}

// Warnings returns what the conversions since the last call raised, including the warnings of every declaration they reach.
func (converter *Converter) Warnings() []semantics.Warning {
	replay := replayer{converter: converter, seenWarning: map[semantics.Warning]bool{}, seenDeclaration: map[semantics.Key]bool{}}
	replay.run(converter.pending)
	converter.pending = nil

	return replay.found
}

type replayer struct {
	converter       *Converter
	seenWarning     map[semantics.Warning]bool
	seenDeclaration map[semantics.Key]bool
	found           []semantics.Warning
}

func (replay *replayer) run(events []event) {
	for _, entry := range events {
		switch {
		case !entry.reached && !replay.seenWarning[entry.warning]:
			replay.seenWarning[entry.warning] = true
			replay.found = append(replay.found, entry.warning)
		case entry.reached && !replay.seenDeclaration[entry.declaration]:
			replay.seenDeclaration[entry.declaration] = true
			replay.run(replay.converter.logs[entry.declaration])
		}
	}
}
