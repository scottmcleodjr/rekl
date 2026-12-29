package handler_test

import (
	"strings"
	"testing"

	"github.com/scottmcleodjr/cwkeyer"
	"github.com/scottmcleodjr/rekl/handler"
	"github.com/scottmcleodjr/rekl/state"
	"github.com/scottmcleodjr/rekl/tui"
)

func TestHelpCommand(t *testing.T) {
	st := state.New()
	keyer := cwkeyer.New(st.Speed, testKey{})
	ui := &testUI{inputFieldText: `\help`}
	inputHandler := handler.InputHandler(keyer, ui, st)

	inputHandler(enterKey)
	if ui.InputText() != "" {
		t.Errorf("got input %q, want empty string", ui.InputText())
	}

	got := ui.lastEvent()
	wantContains := []string{
		"Commands:",
		`\speed <wpm>`,
		`\<0-9> <text>`,
		`\messages`,
		`\help`,
		`\clear`,
		`\quit`,
		"Hotkeys:",
		"Up Arrow",
		"Down Arrow",
		"Shift+<0-9>",
		"ESC",
	}

	for _, want := range wantContains {
		if !strings.Contains(got, want) {
			t.Errorf("help output missing %q", want)
		}
	}
}

func TestClearCommand(t *testing.T) {
	st := state.New()
	keyer := cwkeyer.New(st.Speed, testKey{})
	ui := &testUI{inputFieldText: `\clear`}
	inputHandler := handler.InputHandler(keyer, ui, st)

	ui.WriteEvent(tui.LevelInfo, "First event")
	ui.WriteEvent(tui.LevelInfo, "Second event")

	inputHandler(enterKey)
	if len(ui.events) != 0 {
		t.Error("ui events not empty after clear command")
	}
	if ui.InputText() != "" {
		t.Errorf("got input %q, want empty string", ui.InputText())
	}
}

func TestQuitCommand(t *testing.T) {
	st := state.New()
	keyer := cwkeyer.New(st.Speed, testKey{})
	ui := &testUI{inputFieldText: `\quit`}
	inputHandler := handler.InputHandler(keyer, ui, st)

	inputHandler(enterKey)
	if !ui.stopped {
		t.Error("ui not stopped after quit command")
	}
}

func TestStopCWHotkey(t *testing.T) {
	st := state.New()
	keyer := cwkeyer.New(st.Speed, testKey{})
	ui := &testUI{inputFieldText: "CQ"}
	inputHandler := handler.InputHandler(keyer, ui, st)

	keyer.QueueMessage("Test message")
	if got := inputHandler(escKey); got != nil {
		t.Errorf("hotkey returned %v, want nil", got)
	}
	if !keyer.SendQueueIsEmpty() {
		t.Error("send queue not empty after stop hotkey")
	}
	if want := "All messages stopped."; ui.lastEvent() != want {
		t.Errorf("got event %q, want %q", ui.lastEvent(), want)
	}
}
