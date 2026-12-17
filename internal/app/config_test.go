package app

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// memStore is a flash stand-in: 4 KiB erase blocks, erased bytes read 0xFF.
type memStore struct {
	data   [8192]byte
	erased []int64 // the (start, n) of every EraseBlocks call, flattened
}

func newMemStore() *memStore {
	s := &memStore{}
	for i := range s.data {
		s.data[i] = 0xFF
	}
	return s
}
func (s *memStore) EraseBlockSize() int64 { return 4096 }
func (s *memStore) EraseBlocks(start, n int64) error {
	s.erased = append(s.erased, start, n)
	for i := start * 4096; i < (start+n)*4096; i++ {
		s.data[i] = 0xFF
	}
	return nil
}
func (s *memStore) WriteAt(p []byte, off int64) (int, error) { return copy(s.data[off:], p), nil }
func (s *memStore) ReadAt(p []byte, off int64) (int, error)  { return copy(p, s.data[off:]), nil }

func TestDefaultConfig(t *testing.T) {
	c := DefaultConfig()
	for i := byte(0); i < 4; i++ {
		if c.Low(i) != .5 || c.High(i) != .65 || !c.IsOn(i) {
			t.Fatalf("pump %d: low %v high %v on %v, want 0.5 0.65 on", i, c.Low(i), c.High(i), c.IsOn(i))
		}
	}
}

func TestSetOnTouchesOnlyItsBit(t *testing.T) {
	c := DefaultConfig()
	c.SetOn(2, false)
	if c.IsOn(2) || !c.IsOn(1) || !c.IsOn(3) || c.State != 0xFB {
		t.Fatalf("state %#x after switching pump 2 off, want 0xfb", c.State)
	}
	c.SetOn(2, true)
	if c.State != 0xFF {
		t.Fatalf("state %#x after switching it back on, want 0xff", c.State)
	}
}

func TestConfigSurvivesAPowerCycle(t *testing.T) {
	s := newMemStore()
	c := DefaultConfig()
	c.SetLow(1, .31)
	c.SetHigh(3, .88)
	c.SetOn(0, false)
	if err := SaveConfig(s, c); err != nil {
		t.Fatal(err)
	}
	if len(s.erased) != 2 || s.erased[0] != 0 || s.erased[1] != 1 {
		t.Fatalf("erase calls %v, want one block at 0", s.erased)
	}
	got, err := LoadConfig(s)
	if err != nil {
		t.Fatal(err)
	}
	if got != c {
		t.Fatalf("loaded %+v, want %+v", got, c)
	}
	if !strings.HasPrefix(string(s.data[:8]), `{"low":[`) {
		t.Fatalf("flash starts %q, want the JSON of the config", s.data[:8])
	}
}

func TestBlankFlashLoadsDefaultsAndSaysSo(t *testing.T) {
	got, err := LoadConfig(newMemStore())
	if err == nil {
		t.Fatal("blank flash loaded without an error")
	}
	if got != DefaultConfig() {
		t.Fatalf("loaded %+v, want the defaults", got)
	}
}

type failStore struct{ memStore }

func (*failStore) ReadAt([]byte, int64) (int, error) { return 0, errors.New("flash read failed") }

func TestUnreadableFlashLoadsDefaultsAndSaysSo(t *testing.T) {
	got, err := LoadConfig(&failStore{})
	if err == nil || err.Error() != "flash read failed" || got != DefaultConfig() {
		t.Fatalf("got %+v, %v; want the defaults and the flash error", got, err)
	}
}

// The flash holds the JSON encoding/json writes, so a config saved by the old
// firmware still loads and one saved now loads in the old one.
func TestSavedTextIsWhatEncodingJSONWrites(t *testing.T) {
	odd := DefaultConfig()
	odd.LowThreshold = [4]float32{0, 1e-9, -0.01, 0.3}
	odd.HighThreshold = [4]float32{0.65, 1, 1e-7, 2e21}
	odd.State = 0
	for _, c := range []Config{DefaultConfig(), odd, {}} {
		want, err := json.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		s := newMemStore()
		if err := SaveConfig(s, c); err != nil {
			t.Fatal(err)
		}
		if got := string(s.data[:len(want)]); got != string(want) || s.data[len(want)] != 0xFF {
			t.Errorf("saved %q, want exactly %q", s.data[:len(want)+1], want)
		}
	}
}

// quietStore is a store that keeps nothing and logs nothing, so a count of
// allocations is the save's own.
type quietStore struct{}

func (quietStore) EraseBlockSize() int64                  { return 4096 }
func (quietStore) EraseBlocks(int64, int64) error         { return nil }
func (quietStore) WriteAt(p []byte, _ int64) (int, error) { return len(p), nil }
func (quietStore) ReadAt([]byte, int64) (int, error)      { return 0, nil }

func TestSavingAllocatesNothing(t *testing.T) {
	c := DefaultConfig()
	if n := testing.AllocsPerRun(50, func() { _ = SaveConfig(quietStore{}, c) }); n != 0 {
		t.Fatalf("SaveConfig allocates %v times", n)
	}
}
