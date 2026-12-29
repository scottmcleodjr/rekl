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
	if ui.lastEventLevel(t) != tui.LevelInfo {
		t.Errorf("got event level %v, want %v", ui.lastEventLevel(t), tui.LevelInfo)
	}

	got := ui.lastEvent(t)
	if !strings.HasPrefix(got, "\n  Commands:\n") {
		t.Errorf("help output missing leading Commands header: %q", got)
	}
	if strings.HasSuffix(got, "\n") {
		t.Errorf("help output should not have a trailing newline: %q", got)
	}

	// Verify deterministic registration order across commands and hotkeys.
	orderedTokens := []string{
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
	lastIdx := -1
	for _, token := range orderedTokens {
		idx := strings.Index(got, token)
		if idx == -1 {
			t.Fatalf("help output missing %q", token)
		}
		if idx <= lastIdx {
			t.Errorf("token %q appeared out of order in help output:\n%s", token, got)
		}
		lastIdx = idx
	}

	// Verify every entry line aligns its " - " separator at the same column.
	dashCol := -1
	for _, line := range strings.Split(got, "\n") {
		if !strings.HasPrefix(line, "    ") {
			continue
		}
		col := strings.Index(line, " - ")
		if col == -1 {
			t.Errorf("entry line missing ' - ' separator: %q", line)
			continue
		}
		if dashCol == -1 {
			dashCol = col
		} else if col != dashCol {
			t.Errorf("misaligned separator at col %d (want %d) in line %q", col, dashCol, line)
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
	if want := "All messages stopped."; ui.lastEvent(t) != want {
		t.Errorf("got event %q, want %q", ui.lastEvent(t), want)
	}
}
