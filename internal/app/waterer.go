package app

import (
	"time"

	ui "github.com/itohio/tinygui"
)

// Pump is one pump's output pin. machine.Pin is one.
type Pump interface {
	Get() bool
	Set(high bool)
	Low()
}

// Waterer watches one soil sensor and runs its pump between two thresholds,
// and is the bar that shows it (Draw, in ui.go).
type Waterer struct {
	ui.WidgetBase
	cfg       *Config
	Active    bool // watering is switched on (LONG_UP)
	index     byte // which pump's thresholds in cfg
	read      func() uint16
	pump      Pump
	LastVal   float32 // the sensor, smoothed, 0 to 1
	setHighTh bool    // the bar edits the high threshold, not the low one
}

// NewWaterer makes pump n's waterer. read returns the sensor's ADC value.
func NewWaterer(n byte, read func() uint16, pump Pump, cfg *Config) *Waterer {
	return &Waterer{
		WidgetBase: ui.NewWidgetBase(barWidth, barHeight),
		cfg:        cfg,
		index:      n,
		read:       read,
		pump:       pump,
	}
}

// Sample mixes one sensor reading into LastVal: a tenth new, nine tenths old.
func (w *Waterer) Sample() {
	w.LastVal = (w.LastVal*9 + float32(w.read())/65535.0) / 10
}

// Control runs the pump for the current LastVal: nothing unless watering is
// active and this pump is on in the config, off at night, else on above the
// high threshold and, once on, until below the low one.
func (w *Waterer) Control(day bool) {
	if !w.Active || !w.cfg.IsOn(w.index) {
		return
	}
	if !day {
		w.pump.Low()
		return
	}
	th := w.cfg.High(w.index)
	if w.pump.Get() {
		th = w.cfg.Low(w.index)
	}
	w.pump.Set(w.LastVal > th)
}

// Tick is one 100 ms step of the watering loop.
func (w *Waterer) Tick(day bool) {
	w.Sample()
	w.Control(day)
}

// IsDay says whether the grow light is on, and the pumps may run: the first
// nine hours of every twenty-four since power-up.
func IsDay(uptime time.Duration) bool {
	return uptime%(24*time.Hour) < 9*time.Hour
}
