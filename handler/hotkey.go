package handler

import (
	"github.com/gdamore/tcell/v2"
	"github.com/scottmcleodjr/cwkeyer"
	"github.com/scottmcleodjr/rekl/state"
	"github.com/scottmcleodjr/rekl/tui"
)

func hotkeyHandler(capture *tcell.EventKey, keyer *cwkeyer.Keyer, ui UserInterface, st *state.State) bool {
	switch capture.Key() {
	case tcell.KeyESC:
		stopCW(keyer, ui)
		return true
	}

	return false
}

func stopCW(keyer *cwkeyer.Keyer, ui UserInterface) {
	keyer.DrainSendQueue()
	ui.WriteEvent(tui.LevelInfo, "All messages stopped.")
}
