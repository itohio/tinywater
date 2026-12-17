package app

import (
	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/gesture"
)

// The three buttons, as the bit numbers Poll takes.
const (
	BtnUp = iota
	BtnDown
	BtnSelect
)

// Hold times, in milliseconds, that make a press a long one.
const (
	longMs     = 1000
	resetMs    = 5000
	debounceMs = 10
)

// Buttons turns the levels of the up, down and select buttons into commands.
// A command comes when a button is let go, and what it is depends on how long
// it was held:
//
//	up      PREV, over 1 s LONG_UP, over 5 s RESET
//	down    NEXT, over 1 s LONG_DOWN
//	select  ENTER, over 1 s ESC
type Buttons struct {
	deb    *gesture.Debouncer
	downAt [3]uint32
}

// NewButtons makes the decoder; the buttons start released.
func NewButtons() Buttons {
	return Buttons{deb: gesture.NewDebouncer(3, debounceMs)}
}

// Poll takes the levels (bit i set when button i is down) at nowMs and
// returns the command a release completes, if any.
func (b *Buttons) Poll(down uint8, nowMs uint32) (ui.UserCommand, bool) {
	e, ok := b.deb.Poll(down, nowMs)
	if !ok {
		return ui.IDLE, false
	}
	if e.Pressed {
		b.downAt[e.Button] = e.AtMs
		return ui.IDLE, false
	}
	held := e.AtMs - b.downAt[e.Button]
	switch e.Button {
	case BtnUp:
		switch {
		case held > resetMs:
			return ui.RESET, true
		case held > longMs:
			return ui.LONG_UP, true
		}
		return ui.PREV, true
	case BtnDown:
		if held > longMs {
			return ui.LONG_DOWN, true
		}
		return ui.NEXT, true
	}
	if held > longMs {
		return ui.ESC, true
	}
	return ui.ENTER, true
}
