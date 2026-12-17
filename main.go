//go:build tinygo

// Command tinywater waters four plants from four soil sensors: a pump runs
// while its sensor reads above the high threshold, until it falls below the
// low one, by day only. Three buttons and a 128 by 64 OLED set the thresholds.
//
// This file is the board: pins, buses, the display and the loop. The watering,
// the screen and the buttons are in internal/app and run on the host in tests.
package main

import (
	"image/color"
	"machine"
	"time"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinywater/internal/app"
	"tinygo.org/x/drivers/ssd1306"
	"tinygo.org/x/drivers/ws2812"
	"tinygo.org/x/tinyfont"
	"tinygo.org/x/tinyfont/freemono"
)

//go:generate tinygo flash -target=pico

var white = color.RGBA{R: 255, G: 255, B: 255, A: 255}

func main() {
	machine.InitADC()

	for _, p := range []machine.Pin{lightR, lightG, lightB, led} {
		p.Configure(machine.PinConfig{Mode: machine.PinOutput})
	}
	for _, p := range []machine.Pin{btnUp, btnDown, btnSelect} {
		p.Configure(machine.PinConfig{Mode: machine.PinInputPullup})
	}
	status := ws2812.NewWS2812(led)
	status.WriteColors([]color.RGBA{{R: 255}})

	machine.I2C0.Configure(machine.I2CConfig{Frequency: 400 * machine.KHz})
	// the display needs this delay to start from a cold reboot
	time.Sleep(time.Second)
	display := ssd1306.NewI2C(machine.I2C0)
	display.Configure(ssd1306.Config{Width: 128, Height: 64, Address: 0x3C, VccState: ssd1306.SWITCHCAPVCC})
	display.ClearDisplay()

	cfg, err := app.LoadConfig(machine.Flash)
	if err != nil {
		tinyfont.WriteLine(&display, &freemono.Regular9pt7b, 0, 11, err.Error(), white)
		if err = app.SaveConfig(machine.Flash, cfg); err != nil {
			tinyfont.WriteLine(&display, &freemono.Regular9pt7b, 0, 22, err.Error(), white)
		}
		display.Display()
		time.Sleep(time.Minute)
	}

	sensors := [4]machine.ADC{{Pin: machine.ADC0}, {Pin: machine.ADC1}, {Pin: machine.ADC2}, {Pin: machine.ADC3}}
	pumps := [4]machine.Pin{pump01, pump02, pump03, pump04}
	var waterers []*app.Waterer
	for i := range pumps {
		pumps[i].Configure(machine.PinConfig{Mode: machine.PinOutput})
		sensors[i].Configure(machine.ADCConfig{})
		read := func() uint16 {
			time.Sleep(time.Microsecond) // the ADC input settles
			return sensors[i].Get()
		}
		waterers = append(waterers, app.NewWaterer(byte(i), read, pumps[i], &cfg))
	}
	dashboard := app.NewDashboard(&cfg, waterers...)

	// the screen draws straight into the display's own buffer, and moves
	// around the panel every second so no pixel burns in
	frame := fb.WrapMono(128, 64, fb.Pages, display.GetBuffer())
	w, h := dashboard.Size()
	ctx := ui.NewRandomContext(frame, time.Second, w, h)

	machine.Watchdog.Configure(machine.WatchdogConfig{TimeoutMillis: 3000})
	machine.Watchdog.Start()

	buttons := app.NewButtons()
	day := false
	start := time.Now()
	// one 10 ms loop: buttons every pass, the watering every 100 ms, a pulse
	// to the screen once a second so it can time out a selection, a frame
	// every 50 ms
	ticker := time.NewTicker(10 * time.Millisecond)
	for tick := 0; ; tick++ {
		now := (<-ticker.C).Sub(start)
		machine.Watchdog.Update()

		var down uint8
		for id, p := range [...]machine.Pin{app.BtnUp: btnUp, app.BtnDown: btnDown, app.BtnSelect: btnSelect} {
			if !p.Get() {
				down |= 1 << id
			}
		}
		if c, ok := buttons.Poll(down, uint32(now/time.Millisecond)); ok {
			switch dashboard.Handle(c) {
			case app.Save:
				app.SaveConfig(machine.Flash, cfg)
			case app.Reset:
				machine.CPUReset()
			}
		}
		if tick%100 == 0 {
			dashboard.Handle(ui.IDLE)
		}
		if tick%10 == 0 {
			if d := app.IsDay(now); d != day {
				day = d
				for _, p := range []machine.Pin{lightR, lightG, lightB} {
					p.Set(day)
				}
			}
			for _, w := range waterers {
				w.Tick(day)
			}
		}
		if tick%5 == 0 {
			status.WriteColors([]color.RGBA{{G: 255}})
			display.ClearBuffer()
			dashboard.Draw(&ctx)
			display.Display()
			status.WriteColors([]color.RGBA{{G: 0}})
		}
	}
}
