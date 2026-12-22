package handler

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/scottmcleodjr/cwkeyer"
	"github.com/scottmcleodjr/rekl/state"
	"github.com/scottmcleodjr/rekl/tui"
)

func hotkeyHandler(capture *tcell.EventKey, keyer *cwkeyer.Keyer, ui UserInterface, st *state.State) bool {
	switch capture.Key() {
	case tcell.KeyUp:
		incrementSpeed(ui, st)
		return true
	case tcell.KeyDown:
		decrementSpeed(ui, st)
		return true
	case tcell.KeyESC:
		stopCW(keyer, ui)
		return true
	}

	position := strings.IndexRune(")!@#$%^&*(", capture.Rune())
	if ui.InputText() == "" && position != -1 {
		sendMessage(keyer, ui, st, position)
		return true
	}

	return false
}

func incrementSpeed(ui UserInterface, st *state.State) {
	err := st.Speed.Increment()
	if err != nil {
		ui.WriteEvent(tui.LevelError, err.Error())
	}
	ui.WriteEvent(tui.LevelInfo, fmt.Sprintf("The CW speed is %d WPM.", st.Speed.WPM()))
}

func decrementSpeed(ui UserInterface, st *state.State) {
	err := st.Speed.Decrement()
	if err != nil {
		ui.WriteEvent(tui.LevelError, err.Error())
	}
	ui.WriteEvent(tui.LevelInfo, fmt.Sprintf("The CW speed is %d WPM.", st.Speed.WPM()))
}

func stopCW(keyer *cwkeyer.Keyer, ui UserInterface) {
	keyer.DrainSendQueue()
	ui.WriteEvent(tui.LevelInfo, "All messages stopped.")
}

func sendMessage(keyer *cwkeyer.Keyer, ui UserInterface, st *state.State, position int) {
	message, err := st.Messages.At(position)
	if err != nil {
		ui.WriteEvent(tui.LevelError, err.Error())
		return
	}

	err = keyer.QueueMessage(message)
	if err != nil {
		ui.WriteEvent(tui.LevelError, err.Error())
		return
	}
	ui.WriteEvent(tui.LevelInfo, fmt.Sprintf("Sending: %s", message))
}
