package handler

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/scottmcleodjr/cwkeyer"
	"github.com/scottmcleodjr/rekl/state"
	"github.com/scottmcleodjr/rekl/tui"
)

// UserInterface is an interface of the TUI methods used by InputHandler.
type UserInterface interface {
	WriteEvent(level tui.Level, message string)
	ClearEvents()
	InputText() string
	ClearInputText()
	StopApp()
}

// InputHandler processes user input to the TUI.  InputHandler accepts a Keyer, TUI,
// and State and returns a function to use as the TUI input field capture function.
func InputHandler(keyer *cwkeyer.Keyer, ui UserInterface, st *state.State) func(*tcell.EventKey) *tcell.EventKey {
	return func(capture *tcell.EventKey) *tcell.EventKey {

		if hotkeyHandler(capture, keyer, ui, st) {
			return nil // Don't return the capture for hotkeys
		}

		if commandHandler(capture, keyer, ui, st) {
			return capture
		}

		if capture.Key() == tcell.KeyEnter {
			message := strings.ToUpper(ui.InputText())
			err := keyer.QueueMessage(message)
			if err != nil {
				ui.WriteEvent(tui.LevelError, err.Error())
				return capture
			}
			ui.WriteEvent(tui.LevelInfo, fmt.Sprintf("Sending: %s", message))
			ui.ClearInputText()
		}

		return capture
	}
}
