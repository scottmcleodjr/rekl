package main

import (
	"flag"
	"fmt"
	"log"
	"runtime/debug"

	"github.com/scottmcleodjr/cwkeyer"
	"github.com/scottmcleodjr/rekl/handler"
	"github.com/scottmcleodjr/rekl/state"
	"github.com/scottmcleodjr/rekl/tui"
)

var version string

const welcomeText = `[::b]Welcome to the K3GDS REKL[::-]

[::i]Written by Scott K3GDS
%s[::-]

Enter "\help" for a list of supported commands.

`

func appVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "devel build"
}

func main() {

	beep := flag.Bool("beep", false, "If the REKL should use a Beep Key instead of a Serial DTR Key")
	portName := flag.String("port", "/dev/ttyUSB0", "Serial port name for Serial DTR Key")
	flag.Parse()

	var key cwkeyer.Key
	var err error
	if *beep {
		key, err = cwkeyer.NewBeepKey(700, 48000, 1200) // Using the suggested values
	} else {
		key, err = cwkeyer.NewSerialDTRKey(*portName, 115200) // Using the suggested value
	}
	if err != nil {
		log.Fatalf("unable to create key: %s", err)
	}

	st := state.New()
	keyer := cwkeyer.New(st.Speed, key)
	ui := tui.New()
	ui.SetInputCapture(handler.InputHandler(keyer, ui, st))
	ui.WriteEvent(tui.LevelInfo, fmt.Sprintf(welcomeText, appVersion()))

	go func() {
		for {
			err := keyer.ProcessSendQueue(false)
			if err != nil {
				ui.WriteEvent(tui.LevelError, err.Error())
			}
		}
	}()

	err = ui.RunApp()
	if err != nil {
		log.Fatal(err)
	}
}
