# Automatic Plant Watering

Four soil sensors, four pumps, a grow light and a 128 by 64 OLED with three buttons. A pump runs while its sensor reads above the high threshold until it falls below the low one, by day only (the first nine hours of every twenty-four after power-up). The thresholds are set on the screen and kept in flash.

| button | short | held over 1 s | held over 5 s |
|---|---|---|---|
| up | previous bar / lower the threshold | watering on or off | restart |
| down | next bar / raise the threshold | save the thresholds | |
| select | open a bar, then switch to its high threshold, then leave | leave | |

The code is in two parts: `main.go` is the board (pins, buses, the display and one 10 ms loop, TinyGo only) and `internal/app` is everything else (watering, the screen, the buttons, the saved config), which runs on the host:

```sh
go test ./...                                   # host tests, with the pixels of every screen
tinygo build -target=pico -size short .         # the RP2040 image
tinygo build -target=pico -print-allocs=tinywater .   # every heap allocation in the app: all in setup
```

Plan: the same waterer will later drive ultrasonic humidifier blocks for the terrarium (no code yet).

The UI is [tinygui](https://github.com/itohio/tinygui), required at a pushed commit.


## Articles

- [tinygui demos: a small screen in a few lines of TinyGo](https://itohi.com/blog/tinygui-small-screen-demos/)

## Using RP2040

## Using DAPLINK instead of STM-LINK v2

Create `bluepill-dap.json` in `tinygo/targets`:

```json
{
	"inherits": ["cortex-m3"],
	"build-tags": ["bluepill", "stm32f103", "stm32f1", "stm32"],
	"serial": "uart",
	"linkerscript": "targets/stm32.ld",
	"extra-files": [
		"src/device/stm32/stm32f103.s"
	],
	"flash-method": "openocd",
	"openocd-interface": "cmsis-dap",
	"openocd-target": "stm32f1x"
}
```

and flash with `tinygo flash --target bluepill-dap`.

NOTE: Bluepill I had did not read ADCs at all - the function call hang.