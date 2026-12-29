package handler_test

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/scottmcleodjr/rekl/tui"
)

var (
	enterKey    = tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)
	escKey      = tcell.NewEventKey(tcell.KeyESC, 0, tcell.ModNone)
	upKey       = tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModNone)
	downKey     = tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone)
	message1Key = tcell.NewEventKey(tcell.KeyRune, '!', tcell.ModNone)
)

// testUI is a stub implementation of UserInterface.
type testUI struct {
	events         []string
	eventLevels    []tui.Level
	inputFieldText string
	stopped        bool
}

func (ui *testUI) WriteEvent(level tui.Level, message string) {
	ui.events = append(ui.events, message)
	ui.eventLevels = append(ui.eventLevels, level)
}

func (ui *testUI) ClearEvents() {
	ui.events = []string{}
	ui.eventLevels = []tui.Level{}
}

func (ui *testUI) InputText() string {
	return ui.inputFieldText
}

func (ui *testUI) ClearInputText() {
	ui.inputFieldText = ""
}

func (ui *testUI) StopApp() {
	ui.stopped = true
}

func (ui *testUI) lastEvent(t *testing.T) string {
	t.Helper()
	if len(ui.events) == 0 {
		t.Fatal("expected at least one event, got none")
	}
	return ui.events[len(ui.events)-1]
}

func (ui *testUI) lastEventLevel(t *testing.T) tui.Level {
	t.Helper()
	if len(ui.eventLevels) == 0 {
		t.Fatal("expected at least one event, got none")
	}
	return ui.eventLevels[len(ui.eventLevels)-1]
}

// testKey is a no-op implementation of cwkeyer.Key.
type testKey struct{}

func (ts testKey) Down() error {
	return nil
}

func (ts testKey) Up() error {
	return nil
}
