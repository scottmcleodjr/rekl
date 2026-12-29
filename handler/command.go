package handler

import (
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/scottmcleodjr/cwkeyer"
	"github.com/scottmcleodjr/rekl/state"
	"github.com/scottmcleodjr/rekl/tui"
)

func commandHandler(capture *tcell.EventKey, keyer *cwkeyer.Keyer, ui UserInterface, st *state.State) bool {
	if !(capture.Key() == tcell.KeyEnter && strings.HasPrefix(ui.InputText(), "\\")) {
		return false
	}

	splitInput := strings.SplitN(ui.InputText(), " ", 2)
	command := splitInput[0]

	switch command {
	case "\\help":
		handleHelpCommand(ui)
		ui.ClearInputText()
	case "\\clear":
		ui.ClearEvents()
		ui.ClearInputText()
	case "\\quit":
		ui.StopApp()
	default:
		ui.WriteEvent(tui.LevelError, "unknown Command")
	}

	return true
}

func handleHelpCommand(ui UserInterface) {
	helpText := `
  Commands:
    \help       - Display this help text
    \quit       - Exit the program
    \clear      - Clear the event view
    \speed      - Display CW speed in WPM
    \speed N    - Set CW speed in WPM
    \messages   - Display all saved messages
    \N <text>   - Save message to slot N (0-9)

  Hotkeys:
    Up Arrow    - Increment speed by 1 WPM
    Down Arrow  - Decrement speed by 1 WPM
    Shift+N     - Send message from slot N (0-9)
    ESC         - Stop sending CW immediately`

	ui.WriteEvent(tui.LevelInfo, helpText)
}
