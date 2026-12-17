package app

import (
	"testing"
	"time"
)

type fakePump struct{ on bool }

func (p *fakePump) Get() bool  { return p.on }
func (p *fakePump) Set(b bool) { p.on = b }
func (p *fakePump) Low()       { p.on = false }

// rig is one waterer reading a settable level.
type rig struct {
	w    *Waterer
	pump *fakePump
	cfg  *Config
	adc  uint16
}

func newRig() *rig {
	r := &rig{pump: &fakePump{}, cfg: new(Config)}
	*r.cfg = DefaultConfig()
	r.w = NewWaterer(0, func() uint16 { return r.adc }, r.pump, r.cfg)
	return r
}

func TestReadingIsSmoothedOverTenSamples(t *testing.T) {
	r := newRig()
	r.adc = 65535
	r.w.Sample()
	if got := r.w.LastVal; got < .0999 || got > .1001 {
		t.Fatalf("first sample: %v, want 0.1", got)
	}
	r.w.Sample()
	if got := r.w.LastVal; got < .1899 || got > .1901 {
		t.Fatalf("second sample: %v, want 0.19", got)
	}
}

func (r *rig) settleAt(v float32) {
	r.w.LastVal = v
	r.adc = uint16(v * 65535)
}

func TestPumpHasHysteresisBetweenTheThresholds(t *testing.T) {
	r := newRig()
	r.w.Active = true
	r.settleAt(.70) // above high (0.65): on
	r.w.Control(true)
	if !r.pump.on {
		t.Fatal("pump off above the high threshold")
	}
	r.settleAt(.55) // between: stays on
	r.w.Control(true)
	if !r.pump.on {
		t.Fatal("pump switched off between the thresholds")
	}
	r.settleAt(.45) // below low (0.5): off
	r.w.Control(true)
	if r.pump.on {
		t.Fatal("pump still on below the low threshold")
	}
	r.settleAt(.55) // between again: stays off
	r.w.Control(true)
	if r.pump.on {
		t.Fatal("pump switched on between the thresholds")
	}
}

func TestPumpIsLeftAloneWhenInactiveOrSwitchedOff(t *testing.T) {
	r := newRig()
	r.settleAt(.9)
	r.w.Control(true) // not active
	if r.pump.on {
		t.Fatal("an inactive waterer pumped")
	}
	r.w.Active = true
	r.cfg.SetOn(0, false)
	r.w.Control(true)
	if r.pump.on {
		t.Fatal("a pump switched off in the config pumped")
	}
}

func TestNoPumpingAtNight(t *testing.T) {
	r := newRig()
	r.w.Active = true
	r.settleAt(.9)
	r.w.Control(true)
	if !r.pump.on {
		t.Fatal("no pumping by day")
	}
	r.w.Control(false)
	if r.pump.on {
		t.Fatal("pump still on at night")
	}
}

func TestTickSamplesThenControls(t *testing.T) {
	r := newRig()
	r.w.Active = true
	r.adc = 0
	r.w.LastVal = .95
	r.w.Tick(true)
	if !r.pump.on || r.w.LastVal >= .95 {
		t.Fatalf("pump %v, last %v: want it on, with the reading mixed in", r.pump.on, r.w.LastVal)
	}
}

func TestIsDayIsTheFirstNineHoursOfEveryTwentyFour(t *testing.T) {
	const h = 3600 * 1e9
	for _, c := range []struct {
		up  int64
		day bool
	}{{0, true}, {9*h - 1, true}, {9 * h, false}, {24*h - 1, false}, {24 * h, true}, {33*h + 1, false}} {
		if got := IsDay(time.Duration(c.up)); got != c.day {
			t.Errorf("uptime %d ns: day %v, want %v", c.up, got, c.day)
		}
	}
}
