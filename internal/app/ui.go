package app

import (
	"image/color"
	"strconv"
	"unsafe"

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

var white = color.RGBA{R: 255, G: 255, B: 255, A: 255}

// Draw draws the bar: a frame, the sensor level as a line, and a tick for
// each threshold. The selected bar is framed twice and the threshold being
// edited is a full-height line.
func (w *Waterer) Draw(ctx ui.Context) {
	x, y := ctx.DisplayPos()
	d := ctx.D()
	y += 4
	ui.VLine(d, x, y+1, barHeight-2, white)
	ui.VLine(d, x+barWidth-1, y+1, barHeight-2, white)
	if w.Selected() {
		ui.VLine(d, x+1, y, barHeight, white)
		ui.VLine(d, x+barWidth-2, y, barHeight, white)
	}
	low := int16(w.cfg.Low(w.index) * barWidth)
	if w.Selected() && !w.setHighTh {
		ui.VLine(d, x+low, y, barHeight, white)
	} else {
		ui.VLine(d, x+low, y+4, 2, white)
	}
	high := int16(w.cfg.High(w.index) * barWidth)
	if w.Selected() && w.setHighTh {
		ui.VLine(d, x+high, y, barHeight, white)
	} else {
		ui.VLine(d, x+high, y+2, 2, white)
	}
	ui.HLine(d, x, y+4, int16(w.LastVal*barWidth), white)
}

// SetSelected selects or deselects the bar; a bar is always selected on its
// low threshold.
func (w *Waterer) SetSelected(s bool) {
	if s {
		w.setHighTh = false
	}
	w.WidgetBase.SetSelected(s)
}

// Interact edits the thresholds: NEXT and PREV move the one being edited by a
// hundredth, ENTER switches from the low one to the high one and from the
// high one leaves the bar.
func (w *Waterer) Interact(cmd ui.UserCommand) bool {
	th := &w.cfg.LowThreshold[w.index]
	if w.setHighTh {
		th = &w.cfg.HighThreshold[w.index]
	}
	switch cmd {
	case ui.NEXT:
		*th += 0.01
	case ui.PREV:
		*th -= 0.01
	case ui.ENTER:
		if w.setHighTh {
			w.SetSelected(false)
			return true
		}
		w.setHighTh = true
	}
	return w.WidgetBase.Interact(cmd)
}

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
	status   [48]byte
}

// NewDashboard puts the waterers' bars and the status line on one screen.
func NewDashboard(cfg *Config, ws ...*Waterer) *Dashboard {
	d := &Dashboard{Waterers: ws}
	items := make([]ui.Widget, 0, len(ws)+1)
	for _, w := range ws {
		items = append(items, w)
	}
	items = append(items, widget.NewLabel(barWidth, 10, &tinyfont.TomThumb, d.Status, white))
	d.Base = container.New(barWidth, 0,
		container.WithLayout[ui.Widget](layout.VList(1)),
		container.WithChildren(items...),
	)
	return d
}

// Status is the status line: o, or # when watering is on, then for the
// selected bar [low level high], the three numbers to three places. It is a
// view of a buffer of the dashboard's own, valid until the next call, so
// drawing it allocates nothing.
func (d *Dashboard) Status() string {
	b := d.status[:0]
	if d.Waterers[0].Active {
		b = append(b, '#')
	} else {
		b = append(b, 'o')
	}
	for _, w := range d.Waterers {
		if w.Selected() {
			b = append(b, " ["...)
			b = strconv.AppendFloat(b, float64(w.cfg.Low(w.index)), 'f', 3, 32)
			b = append(b, ' ')
			b = strconv.AppendFloat(b, float64(w.LastVal), 'f', 3, 32)
			b = append(b, ' ')
			b = strconv.AppendFloat(b, float64(w.cfg.High(w.index)), 'f', 3, 32)
			b = append(b, ']')
			break
		}
	}
	return unsafe.String(&d.status[0], len(b))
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
