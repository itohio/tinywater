package app

import (
	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/container"
	"github.com/itohio/tinygui/layout"
	"github.com/itohio/tinygui/widget"
	"tinygo.org/x/tinyfont"
)

// The bars are 120 by 8 pixels, a pixel narrower than the display's margin
// needs for the screen to move around it (ui.RandomContext).
const (
	barWidth  = 120
	barHeight = 8
)

// theme is the display's: one colour on dark, and the small font at a line
// height that puts its baseline ten pixels down.
var theme = func() ui.Theme {
	t := *ui.DefaultTheme
	t.Font, t.LineH = &tinyfont.TomThumb, 13
	return t
}()

// Action is what the board has to do after a command that the screen does not
// handle itself.
type Action uint8

const (
	None  Action = iota
	Save         // LONG_DOWN: write the config to flash
	Reset        // RESET: restart the chip
)

// Dashboard is the screen: a bar for each waterer in a column and a status
// line under them.
type Dashboard struct {
	*container.Base[ui.Widget]
	Waterers []*Waterer
}

// NewDashboard puts the waterers' bars and the status line on one screen.
func NewDashboard(cfg *Config, ws ...*Waterer) *Dashboard {
	d := &Dashboard{Waterers: ws}
	items := make([]ui.Widget, 0, len(ws)+1)
	for _, w := range ws {
		items = append(items, ui.Shift(w, 0, 4)) // the bar sits four pixels below its slot
	}
	items = append(items, newStatusLine(d))
	d.Base = container.New(barWidth, 0,
		container.WithLayout[ui.Widget](layout.VList(1)),
		container.WithChildren(items...),
	)
	return d
}

// selected is the bar being edited, nil when none is.
func (d *Dashboard) selected() *Waterer {
	for _, w := range d.Waterers {
		if w.Selected() {
			return w
		}
	}
	return nil
}

// statusLine is the line under the bars: o, or # when watering is on, then for
// the selected bar [low level high], the three numbers to three places. Alone,
// the marker is drawn; with a bar selected, the row of it and the numbers.
type statusLine struct {
	ui.WidgetBase
	d      *Dashboard
	marker *widget.Label
	row    *container.Base[ui.Widget]
}

// milli is a 0 to 1 number in thousandths, rounded.
func milli(v float32) int32 { return int32(v*1000 + 0.5) }

func newStatusLine(d *Dashboard) *statusLine {
	s := &statusLine{WidgetBase: ui.NewWidgetBase(barWidth, 10), d: d}
	mark := func() string {
		if d.Waterers[0].Active {
			return "#"
		}
		return "o"
	}
	newMark := func() *widget.Label {
		return widget.NewLabel(uint16(ui.TextWidth(theme.Font, "o")), 10, theme.Font, mark, theme.FG)
	}
	s.marker = newMark()
	// shown is the number of the selected bar, 0 while none is
	shown := func(of func(*Waterer) float32) func() int32 {
		return func() int32 {
			if w := d.selected(); w != nil {
				return milli(of(w))
			}
			return 0
		}
	}
	value := func(prefix, suffix string, of func(*Waterer) float32) ui.Widget {
		return widget.NewFitValueLabel(&theme, widget.Format{Decimals: 3, Prefix: prefix, Suffix: suffix}, shown(of))
	}
	s.row = container.New(barWidth, 10, container.WithLayout[ui.Widget](layout.HList(0)),
		container.WithChildren[ui.Widget](newMark(),
			value(" [", "", func(w *Waterer) float32 { return *w.Low }),
			value(" ", "", func(w *Waterer) float32 { return w.LastVal }),
			value(" ", "]", func(w *Waterer) float32 { return *w.High })))
	return s
}

// Draw draws the marker and, with a bar selected, its three numbers after it.
func (s *statusLine) Draw(ctx ui.Context) {
	if s.d.selected() == nil {
		s.marker.Draw(ctx)
		return
	}
	s.row.Draw(ctx)
}

// Handle gives a command to the screen and says what the board must do if the
// screen did not take it. LONG_UP, which the screen does not take, switches
// watering on or off on every waterer and stops the pumps.
func (d *Dashboard) Handle(c ui.UserCommand) Action {
	if d.Interact(c) {
		return None
	}
	switch c {
	case ui.RESET:
		return Reset
	case ui.LONG_DOWN:
		return Save
	case ui.LONG_UP:
		for _, w := range d.Waterers {
			w.Active = !w.Active
			w.pump.Low()
		}
	}
	return None
}
