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
		items = append(items, w)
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
// the selected bar [low level high], the three numbers to three places.
type statusLine struct {
	ui.WidgetBase
	d                      *Dashboard
	sel                    *Waterer
	marker                 *widget.Label
	low, level, high       *widget.ValueLabel
	lowAt, levelAt, highAt int16
	shifted                shifted
}

// shifted is a context moved by dx and dy, for a label that starts after the
// text before it and for the bars, which sit four pixels below their slot.
type shifted struct {
	ui.Context
	dx, dy int16
}

func (s *shifted) DisplayPos() (int16, int16) {
	x, y := s.Context.DisplayPos()
	return x + s.dx, y + s.dy
}

// Draw draws the bar four pixels below the top of its slot, as the screen
// always had it.
func (w *Waterer) Draw(ctx ui.Context) {
	w.at.Context, w.at.dy = ctx, 4
	w.ThresholdBar.Draw(&w.at)
}

// milli is a 0 to 1 number in thousandths, rounded.
func milli(v float32) int32 { return int32(v*1000 + 0.5) }

func newStatusLine(d *Dashboard) *statusLine {
	s := &statusLine{WidgetBase: ui.NewWidgetBase(barWidth, 10), d: d}
	s.marker = widget.NewLabel(barWidth, 10, theme.Font, func() string {
		if d.Waterers[0].Active {
			return "#"
		}
		return "o"
	}, theme.FG)
	three := widget.Format{Decimals: 3}
	first, mid, last := three, three, three
	first.Prefix, mid.Prefix, last.Prefix, last.Suffix = " [", " ", " ", "]"
	size := func(w, h uint16, f widget.Format, get func() int32) *widget.ValueLabel {
		return widget.NewValueLabel(&theme, w, h, f, get)
	}
	s.low = size(barWidth, 10, first, func() int32 { return milli(*s.sel.Low) })
	s.level = size(barWidth, 10, mid, func() int32 { return milli(s.sel.LastVal) })
	s.high = size(barWidth, 10, last, func() int32 { return milli(*s.sel.High) })
	s.lowAt = ui.TextWidth(theme.Font, "o")
	s.levelAt = s.lowAt + ui.TextWidth(theme.Font, " [0.000")
	s.highAt = s.levelAt + ui.TextWidth(theme.Font, " 0.000")
	return s
}

// Draw draws the marker and, with a bar selected, its three numbers, each
// where the text before it ends.
func (s *statusLine) Draw(ctx ui.Context) {
	s.marker.Draw(ctx)
	if s.sel = s.d.selected(); s.sel == nil {
		return
	}
	s.shifted.Context = ctx
	for _, p := range [...]struct {
		l  *widget.ValueLabel
		at int16
	}{{s.low, s.lowAt}, {s.level, s.levelAt}, {s.high, s.highAt}} {
		s.shifted.dx = p.at
		p.l.Draw(&s.shifted)
	}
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
