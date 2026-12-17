package app

import (
	"bytes"
	"encoding/json"
	"math"
	"strconv"
)

// Config is what the owner sets and the flash keeps: the two moisture
// thresholds of each pump (0 to 1, as a fraction of the ADC range) and a bit
// per pump that says whether it may run at all.
type Config struct {
	LowThreshold  [4]float32 `json:"low"`
	HighThreshold [4]float32 `json:"high"`
	State         byte       `json:"state"`
}

// DefaultConfig is what a blank or unreadable flash loads: every pump on,
// switching on above 0.65 and off below 0.5.
func DefaultConfig() Config {
	return Config{
		LowThreshold:  [4]float32{.5, .5, .5, .5},
		HighThreshold: [4]float32{.65, .65, .65, .65},
		State:         0xff,
	}
}

func (c Config) Low(i byte) float32  { return c.LowThreshold[i] }
func (c Config) High(i byte) float32 { return c.HighThreshold[i] }
func (c Config) IsOn(i byte) bool    { return c.State&(1<<i) != 0 }

func (c *Config) SetLow(i byte, val float32)  { c.LowThreshold[i] = val }
func (c *Config) SetHigh(i byte, val float32) { c.HighThreshold[i] = val }
func (c *Config) SetOn(i byte, on bool) {
	if on {
		c.State |= 1 << i
	} else {
		c.State &^= 1 << i
	}
}

// Store is the flash the config lives in: one JSON text at offset 0.
// machine.Flash is one.
type Store interface {
	ReadAt(p []byte, off int64) (int, error)
	WriteAt(p []byte, off int64) (int, error)
	EraseBlockSize() int64
	EraseBlocks(start, n int64) error
}

// saveBuf holds the JSON that SaveConfig writes: a package variable, so saving
// from the button loop allocates nothing.
var saveBuf [160]byte

// SaveConfig erases the first block of the store and writes c there as JSON,
// the text encoding/json would write (appendJSON builds it without a heap
// allocation).
func SaveConfig(s Store, c Config) error {
	msg := c.appendJSON(saveBuf[:0])
	needed := int64(len(msg)) / s.EraseBlockSize()
	if needed == 0 {
		needed = 1
	}
	if err := s.EraseBlocks(0, needed); err != nil {
		return err
	}
	_, err := s.WriteAt(msg, 0)
	return err
}

// appendJSON appends what json.Marshal(c) returns.
func (c Config) appendJSON(b []byte) []byte {
	arr := func(name string, v *[4]float32) {
		b = append(b, '"')
		b = append(b, name...)
		b = append(b, `":[`...)
		for i, f := range v {
			if i > 0 {
				b = append(b, ',')
			}
			b = appendFloat32(b, f)
		}
		b = append(b, ']')
	}
	b = append(b, '{')
	arr("low", &c.LowThreshold)
	b = append(b, ',')
	arr("high", &c.HighThreshold)
	b = append(b, `,"state":`...)
	b = strconv.AppendUint(b, uint64(c.State), 10)
	return append(b, '}')
}

// appendFloat32 formats f the way encoding/json does: the shortest text that
// reads back as f, in exponent form below 1e-6 and from 1e21.
func appendFloat32(b []byte, f float32) []byte {
	abs := math.Abs(float64(f))
	format := byte('f')
	if abs != 0 && (float32(abs) < 1e-6 || float32(abs) >= 1e21) {
		format = 'e'
	}
	b = strconv.AppendFloat(b, float64(f), format, -1, 32)
	if format == 'e' { // e-09 is written e-9
		if n := len(b); n >= 4 && b[n-4] == 'e' && b[n-3] == '-' && b[n-2] == '0' {
			b[n-2] = b[n-1]
			b = b[:n-1]
		}
	}
	return b
}

// LoadConfig reads the saved config. When the flash is blank or unreadable it
// returns DefaultConfig and the reason, so the caller can show it and save the
// defaults.
func LoadConfig(s Store) (Config, error) {
	saved := make([]byte, 1024)
	if _, err := s.ReadAt(saved, 0); err != nil {
		return DefaultConfig(), err
	}
	var c Config
	if err := json.NewDecoder(bytes.NewReader(saved)).Decode(&c); err != nil {
		return DefaultConfig(), err
	}
	return c, nil
}
