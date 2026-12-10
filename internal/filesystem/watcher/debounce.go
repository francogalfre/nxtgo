package watcher

import "time"

// debouncer fires once, debounce after the last restart.
type debouncer struct {
	timer *time.Timer
}

func (pause *debouncer) restart() {
	if pause.timer != nil {
		pause.timer.Stop()
	}

	pause.timer = time.NewTimer(debounce)
}

// elapsed is nil, which never fires, until restart is called.
func (pause *debouncer) elapsed() <-chan time.Time {
	if pause.timer == nil {
		return nil
	}

	return pause.timer.C
}

func (pause *debouncer) clear() {
	pause.timer = nil
}
