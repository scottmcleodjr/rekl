package main

import (
	"flag"
	"log"

	"github.com/scottmcleodjr/cwkeyer"
	"github.com/scottmcleodjr/rekl/handler"
	"github.com/scottmcleodjr/rekl/state"
	"github.com/scottmcleodjr/rekl/tui"
)

const welcomeText = `[::b]Welcome to the K3GDS REKL[::-]

[::i]Written by Scott K3GDS
v0.2.3[::-]

Enter "\help" for a list of supported commands.

`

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
	ui.WriteEvent(tui.LevelInfo, welcomeText)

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
