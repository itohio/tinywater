package app

import (
	"testing"

	ui "github.com/itohio/tinygui"
)

// hold presses button b at 100 ms and lets go ms later, polling every 5 ms,
// and returns the commands that came out.
func hold(t *testing.T, b Buttons, id uint8, ms uint32) []ui.UserCommand {
	t.Helper()
	var out []ui.UserCommand
	poll := func(down uint8, now uint32) {
		if c, ok := b.Poll(down, now); ok {
			out = append(out, c)
		}
	}
	for now := uint32(0); now < 100; now += 5 {
		poll(0, now)
	}
	for now := uint32(100); now < 100+ms; now += 5 {
		poll(1<<id, now)
	}
	for now := 100 + ms; now < 100+ms+100; now += 5 {
		poll(0, now)
	}
	return out
}

func TestButtonsMapShortAndLongPresses(t *testing.T) {
	for _, c := range []struct {
		name string
		id   uint8
		ms   uint32
		want ui.UserCommand
	}{
		{"up short", BtnUp, 200, ui.PREV},
		{"up 1.5 s", BtnUp, 1500, ui.LONG_UP},
		{"up 5.5 s", BtnUp, 5500, ui.RESET},
		{"down short", BtnDown, 200, ui.NEXT},
		{"down 1.5 s", BtnDown, 1500, ui.LONG_DOWN},
		{"down 5.5 s", BtnDown, 5500, ui.LONG_DOWN},
		{"select short", BtnSelect, 200, ui.ENTER},
		{"select 1.5 s", BtnSelect, 1500, ui.ESC},
	} {
		got := hold(t, NewButtons(), c.id, c.ms)
		if len(got) != 1 || got[0] != c.want {
			t.Errorf("%s: commands %v, want [%v]", c.name, got, c.want)
		}
	}
}

func TestNothingPressedMakesNoCommand(t *testing.T) {
	b := NewButtons()
	for now := uint32(0); now < 2000; now += 5 {
		if c, ok := b.Poll(0, now); ok {
			t.Fatalf("command %v from released buttons", c)
		}
	}
}

func TestABounceMakesNoCommand(t *testing.T) {
	b := NewButtons()
	var got []ui.UserCommand
	for now, i := uint32(0), 0; now < 400; now, i = now+2, i+1 {
		down := uint8(0)
		if now >= 100 && now < 108 && i%2 == 0 { // 4 ms blips on the up button
			down = 1 << BtnUp
		}
		if c, ok := b.Poll(down, now); ok {
			got = append(got, c)
		}
	}
	if len(got) != 0 {
		t.Fatalf("a contact bounce made %v", got)
	}
}
