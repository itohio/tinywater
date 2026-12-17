package app

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinygui/uitest"
)

// screenRig is a dashboard of four waterers on a 128 by 64 mono display, the
// way the board wires it, with pumps and sensors replaced by fakes.
type screenRig struct {
	d     *Dashboard
	cfg   *Config
	pumps [4]*fakePump
	mono  *fb.Mono
	ctx   ui.RandomContext
}

func newScreen() *screenRig {
	r := &screenRig{cfg: new(Config), mono: fb.NewMono(128, 64, fb.Pages)}
	*r.cfg = DefaultConfig()
	var ws []*Waterer
	for i := range r.pumps {
		r.pumps[i] = &fakePump{}
		ws = append(ws, NewWaterer(byte(i), func() uint16 { return 0 }, r.pumps[i], r.cfg))
	}
	r.d = NewDashboard(r.cfg, ws...)
	w, h := r.d.Size()
	r.ctx = ui.NewRandomContext(r.mono, time.Hour, w, h) // no shift during a test
	for i, v := range []float32{.2, .55, .7, .9} {
		r.d.Waterers[i].LastVal = v
	}
	return r
}

// render draws the dashboard into a fresh frame and returns it as text, a
// '#' per lit pixel, the format of testdata.
func (r *screenRig) render() string {
	r.mono.Clear(fb.Dark)
	r.d.Draw(&r.ctx)
	var sb strings.Builder
	for y := int16(0); y < 64; y++ {
		for x := int16(0); x < 128; x++ {
			if r.mono.IsLit(int(x), int(y)) {
				sb.WriteByte('#')
			} else {
				sb.WriteByte('.')
			}
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

func (r *screenRig) press(cmds ...ui.UserCommand) {
	for _, c := range cmds {
		r.d.Interact(c)
	}
}

// statusRow is the first pixel row of the status line (four bars of nine
// pixels).
const statusRow = 40

func readPicture(t *testing.T, file string) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", file))
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(string(b), "\n")
}

// golden compares a render with the picture kept for it (testdata/screen-*,
// the screen as the three library pieces draw it) and with the picture the
// app drew before the port (testdata/before-*, taken from itohio/tinywater
// 870e01e on the tinygui it pinned): the status line is the same pixel for
// pixel, and in each row of the bars every lit pixel is within one column of
// a lit pixel of the old picture and the other way round, because the library's
// bar puts a mark at fraction times (width - 1), the old one at fraction times
// width.
func golden(t *testing.T, name, got string) {
	t.Helper()
	if want := strings.Join(readPicture(t, "screen-"+name+".txt"), "\n"); got != want {
		t.Fatalf("%s differs from testdata/screen-%s.txt", name, name)
	}
	gl, bl := strings.Split(got, "\n"), readPicture(t, "before-"+name+".txt")
	near := func(row string, x int) bool {
		for i := max(x-1, 0); i <= min(x+1, len(row)-1); i++ {
			if row[i] == '#' {
				return true
			}
		}
		return false
	}
	for y := range bl {
		if y >= statusRow {
			if gl[y] != bl[y] {
				t.Fatalf("%s: the status line differs from the picture before the port at row %d:\n got %s\nwant %s", name, y, gl[y], bl[y])
			}
			continue
		}
		for x := 0; x < len(bl[y]); x++ {
			if gl[y][x] == '#' && !near(bl[y], x) || bl[y][x] == '#' && !near(gl[y], x) {
				t.Fatalf("%s: row %d column %d moved by more than a pixel since before the port", name, y, x)
			}
		}
	}
}

func TestScreensDrawAsBeforeThePort(t *testing.T) {
	r := newScreen()
	golden(t, "1-idle", r.render())
	r.press(ui.NEXT) // selects the first bar
	golden(t, "2-row0-selected", r.render())
	r.press(ui.NEXT, ui.NEXT)
	golden(t, "3-row2-selected", r.render())
	r.press(ui.ENTER, ui.NEXT, ui.NEXT) // edit the low threshold: +0.02
	golden(t, "4-row2-low-edited", r.render())
	r.press(ui.ENTER, ui.PREV) // switch to the high threshold: -0.01
	golden(t, "5-row2-high-edited", r.render())
	r.d.Waterers[0].Active = true
	golden(t, "6-active-marker", r.render())
}

func TestThresholdsMoveByAHundredth(t *testing.T) {
	r := newScreen()
	r.press(ui.NEXT, ui.NEXT, ui.ENTER) // second bar, active: edits its low threshold
	r.press(ui.NEXT, ui.NEXT, ui.PREV)
	if got := r.cfg.LowThreshold[1]; got < .5099 || got > .5101 {
		t.Fatalf("low threshold of bar 1 = %v, want 0.51", got)
	}
	if r.cfg.HighThreshold[1] != .65 {
		t.Fatalf("high threshold moved to %v while the low one was being edited", r.cfg.HighThreshold[1])
	}
	r.press(ui.ENTER, ui.NEXT) // now the high one
	if got := r.cfg.HighThreshold[1]; got < .6599 || got > .6601 {
		t.Fatalf("high threshold = %v, want 0.66", got)
	}
}

func TestEnterTwiceInABarLeavesIt(t *testing.T) {
	r := newScreen()
	r.press(ui.NEXT, ui.ENTER)
	if !r.d.Waterers[0].Selected() {
		t.Fatal("first bar not selected")
	}
	r.press(ui.ENTER) // to the high threshold
	if !r.d.Waterers[0].Selected() {
		t.Fatal("left the bar at the first ENTER")
	}
	if !r.d.Interact(ui.ENTER) { // second ENTER leaves the bar: handled
		t.Fatal("the leaving ENTER was not handled")
	}
	if r.d.Waterers[0].Selected() {
		t.Fatal("still selected after the second ENTER")
	}
}

func TestEscLeavesTheBar(t *testing.T) {
	r := newScreen()
	r.press(ui.NEXT, ui.ENTER, ui.ESC)
	if r.d.Waterers[0].Selected() {
		t.Fatal("ESC did not deselect the bar")
	}
}

func TestHandleReportsWhatTheBoardMustDo(t *testing.T) {
	r := newScreen()
	for _, w := range r.d.Waterers {
		w.pump.Set(true)
	}
	if a := r.d.Handle(ui.LONG_UP); a != None {
		t.Fatalf("LONG_UP asked the board for %v", a)
	}
	for i, w := range r.d.Waterers {
		if !w.Active || r.pumps[i].on {
			t.Fatalf("waterer %d: active %v pump %v after LONG_UP, want active with the pump off", i, w.Active, r.pumps[i].on)
		}
	}
	r.d.Handle(ui.LONG_UP)
	if r.d.Waterers[0].Active {
		t.Fatal("a second LONG_UP did not switch watering off again")
	}
	if a := r.d.Handle(ui.LONG_DOWN); a != Save {
		t.Fatalf("LONG_DOWN = %v, want Save", a)
	}
	if a := r.d.Handle(ui.RESET); a != Reset {
		t.Fatalf("RESET = %v, want Reset", a)
	}
}

func TestAnActiveBarTakesNextButNotLongDown(t *testing.T) {
	r := newScreen()
	r.press(ui.NEXT, ui.ENTER) // first bar active
	if a := r.d.Handle(ui.LONG_DOWN); a != Save {
		t.Fatalf("LONG_DOWN with a bar active = %v, want Save: the bar does not take it", a)
	}
	if a := r.d.Handle(ui.NEXT); a != None || r.cfg.LowThreshold[0] < .5099 || r.cfg.LowThreshold[0] > .5101 {
		t.Fatalf("NEXT in an active bar: action %v, low %v; want the bar to take it (+0.01)", a, r.cfg.LowThreshold[0])
	}
}

func TestDrawingAllocatesNothing(t *testing.T) {
	r := newScreen()
	r.press(ui.NEXT) // a selected bar draws the status numbers too
	uitest.ZeroAllocDraw(t, r.d, &r.ctx)
}

// TestWriteRenders writes the six screens of TestScreensDrawAsBeforeThePort as
// PNG files, four times enlarged, into the directory named by WATER_RENDER_DIR
// (it does nothing without it): the "after" pictures of the port.
func TestWriteRenders(t *testing.T) {
	dir := os.Getenv("WATER_RENDER_DIR")
	if dir == "" {
		t.Skip("WATER_RENDER_DIR is not set")
	}
	write := func(name string, r *screenRig) {
		const k = 4
		r.render()
		img := image.NewGray(image.Rect(0, 0, 128*k, 64*k))
		for y := 0; y < 64*k; y++ {
			for x := 0; x < 128*k; x++ {
				if r.mono.IsLit(x/k, y/k) {
					img.SetGray(x, y, color.Gray{Y: 255})
				}
			}
		}
		f, err := os.Create(filepath.Join(dir, "after-"+name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
	}
	r := newScreen()
	write("1-idle", r)
	r.press(ui.NEXT)
	write("2-row0-selected", r)
	r.press(ui.NEXT, ui.NEXT)
	write("3-row2-selected", r)
	r.press(ui.ENTER, ui.NEXT, ui.NEXT)
	write("4-row2-low-edited", r)
	r.press(ui.ENTER, ui.PREV)
	write("5-row2-high-edited", r)
	r.d.Waterers[0].Active = true
	write("6-active-marker", r)
}

func TestThresholdsNeverCross(t *testing.T) {
	r := newScreen()
	r.press(ui.NEXT, ui.ENTER) // first bar, low threshold 0.5, high 0.65
	for range 30 {
		r.press(ui.NEXT) // up to the high threshold and past it
	}
	if lo, hi := r.cfg.LowThreshold[0], r.cfg.HighThreshold[0]; lo > hi {
		t.Fatalf("low threshold %v went above the high one %v", lo, hi)
	}
	r.press(ui.ENTER)
	for range 300 {
		r.press(ui.NEXT) // the high threshold up past the top
	}
	if hi := r.cfg.HighThreshold[0]; hi > 1 {
		t.Fatalf("high threshold %v went above 1", hi)
	}
}
