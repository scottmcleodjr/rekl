package handler_test

import (
	"strings"
	"testing"

	"github.com/scottmcleodjr/cwkeyer"
	"github.com/scottmcleodjr/rekl/handler"
	"github.com/scottmcleodjr/rekl/state"
	"github.com/scottmcleodjr/rekl/tui"
)

func TestHelp(t *testing.T) {
	st := state.New()
	keyer := cwkeyer.New(st.Speed, testKey{})
	ui := &testUI{}
	inputHandler := handler.InputHandler(keyer, ui, st)

	ui.inputFieldText = "\\help"
	inputHandler(enterKey)

	got := ui.lastEvent()
	wantContains := []string{
		"Commands:",
		"\\help",
		"\\quit",
		"\\speed",
		"Hotkeys:",
		"Up Arrow",
		"ESC",
	}

	for _, want := range wantContains {
		if !strings.Contains(got, want) {
			t.Errorf("help output missing %q", want)
		}
	}
}

func TestClear(t *testing.T) {
	st := state.New()
	keyer := cwkeyer.New(st.Speed, testKey{})
	ui := &testUI{}
	inputHandler := handler.InputHandler(keyer, ui, st)

	ui.WriteEvent(tui.LevelInfo, "First event")
	ui.WriteEvent(tui.LevelInfo, "Second event")

	ui.inputFieldText = "\\clear"
	inputHandler(enterKey)
	if len(ui.events) != 0 {
		t.Error("ui events not empty after clear command")
	}
}

func TestQuit(t *testing.T) {
	st := state.New()
	keyer := cwkeyer.New(st.Speed, testKey{})
	ui := &testUI{}
	inputHandler := handler.InputHandler(keyer, ui, st)

	ui.inputFieldText = "\\quit"
	inputHandler(enterKey)
	if !ui.stopped {
		t.Error("ui not stopped after quit command")
	}
}
