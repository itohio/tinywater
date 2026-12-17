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
	holds *gesture.HoldTiers
}

// NewButtons makes the decoder; the buttons start released.
func NewButtons() Buttons {
	return Buttons{holds: gesture.NewHoldTiers(3, debounceMs, longMs, resetMs)}
}

// commands is the command of each button for a hold in each tier; the last
// tier of a button that has fewer repeats its last command.
var commands = [3][3]ui.UserCommand{
	BtnUp:     {ui.PREV, ui.LONG_UP, ui.RESET},
	BtnDown:   {ui.NEXT, ui.LONG_DOWN, ui.LONG_DOWN},
	BtnSelect: {ui.ENTER, ui.ESC, ui.ESC},
}

// Poll takes the levels (bit i set when button i is down) at nowMs and
// returns the command a release completes, if any.
func (b *Buttons) Poll(down uint8, nowMs uint32) (ui.UserCommand, bool) {
	r, ok := b.holds.Poll(down, nowMs)
	if !ok {
		return ui.IDLE, false
	}
	return commands[r.Button][r.Tier], true
}
