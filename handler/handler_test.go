package handler_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/scottmcleodjr/cwkeyer"
	"github.com/scottmcleodjr/rekl/handler"
	"github.com/scottmcleodjr/rekl/state"
	"github.com/scottmcleodjr/rekl/tui"
)

func TestCWSend(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantCW     bool
		wantInput  string
		wantEvents int
		wantLevel  tui.Level
	}{
		{
			name:       "valid CW clears input and logs info",
			input:      "CQ CQ CQ DE K3GDS",
			wantCW:     true,
			wantInput:  "",
			wantEvents: 1,
			wantLevel:  tui.LevelInfo,
		},
		{
			name:       "invalid character leaves input untouched and logs error",
			input:      "5NN @ TU",
			wantCW:     false,
			wantInput:  "5NN @ TU",
			wantEvents: 1,
			wantLevel:  tui.LevelError,
		},
		{
			name:       "empty input does nothing",
			input:      "",
			wantCW:     false,
			wantInput:  "",
			wantEvents: 0,
		},
		{
			name:       "whitespace-only input clears input without sending",
			input:      "   ",
			wantCW:     false,
			wantInput:  "",
			wantEvents: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := state.New()
			keyer := cwkeyer.New(st.Speed, testKey{})
			ui := &testUI{inputFieldText: tt.input}
			inputHandler := handler.InputHandler(keyer, ui, st)

			inputHandler(enterKey)
			if keyer.SendQueueIsEmpty() && tt.wantCW {
				t.Errorf("got empty keyer send queue, want items in queue for input %q", tt.input)
			}
			if !keyer.SendQueueIsEmpty() && !tt.wantCW {
				t.Errorf("got items in keyer send queue, want empty queue for input %q", tt.input)
			}
			if ui.InputText() != tt.wantInput {
				t.Errorf("got input %q, want %q", ui.InputText(), tt.wantInput)
			}
			if len(ui.events) != tt.wantEvents {
				t.Fatalf("got %d events (%v), want %d", len(ui.events), ui.events, tt.wantEvents)
			}
			if tt.wantEvents > 0 && ui.lastEventLevel() != tt.wantLevel {
				t.Errorf("got event level %v, want %v", ui.lastEventLevel(), tt.wantLevel)
			}
		})
	}
}

func TestUnknownCommand(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantEvent string
	}{
		{
			name:      "unknown command without arg",
			input:     `\bogus`,
			wantEvent: `unknown command: \bogus`,
		},
		{
			name:      "unknown command with arg",
			input:     `\bogus 123`,
			wantEvent: `unknown command: \bogus`,
		},
		{
			name:      "uppercase unknown command",
			input:     `\BOGUS`,
			wantEvent: `unknown command: \bogus`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := state.New()
			keyer := cwkeyer.New(st.Speed, testKey{})
			ui := &testUI{inputFieldText: tt.input}
			inputHandler := handler.InputHandler(keyer, ui, st)

			if got := inputHandler(enterKey); got != enterKey {
				t.Errorf("got %v, want %v", got, enterKey)
			}
			if !keyer.SendQueueIsEmpty() {
				t.Error("unknown command queued CW message")
			}
			if ui.InputText() != tt.input {
				t.Errorf("got input %q, want untouched %q", ui.InputText(), tt.input)
			}
			if ui.lastEventLevel() != tui.LevelError {
				t.Errorf("got event level %v, want %v", ui.lastEventLevel(), tui.LevelError)
			}
			if ui.lastEvent() != tt.wantEvent {
				t.Errorf("got event %q, want %q", ui.lastEvent(), tt.wantEvent)
			}
		})
	}
}

func TestCommandCaseInsensitive(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantWPM   int
		wantEvent string
	}{
		{
			name:      "uppercase speed command with arg",
			input:     `\SPEED 30`,
			wantWPM:   30,
			wantEvent: "The CW speed is 30 WPM.",
		},
		{
			name:      "mixed-case speed command without arg",
			input:     `\SpEeD`,
			wantWPM:   state.InitialWPM,
			wantEvent: fmt.Sprintf("The CW speed is %d WPM.", state.InitialWPM),
		},
		{
			name:      "uppercase messages command",
			input:     `\MESSAGES`,
			wantWPM:   state.InitialWPM,
			wantEvent: "Messages:",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := state.New()
			keyer := cwkeyer.New(st.Speed, testKey{})
			ui := &testUI{inputFieldText: tt.input}
			inputHandler := handler.InputHandler(keyer, ui, st)

			inputHandler(enterKey)
			if st.Speed.WPM() != tt.wantWPM {
				t.Errorf("got %d WPM, want %d WPM", st.Speed.WPM(), tt.wantWPM)
			}
			if ui.InputText() != "" {
				t.Errorf("got input %q, want empty string", ui.InputText())
			}
			if ui.lastEventLevel() != tui.LevelInfo {
				t.Errorf("got event level %v, want %v", ui.lastEventLevel(), tui.LevelInfo)
			}
			if !strings.Contains(ui.lastEvent(), tt.wantEvent) {
				t.Errorf("got event %q, want substring %q", ui.lastEvent(), tt.wantEvent)
			}
		})
	}
}

func TestCommandErrorLogsAndPreservesInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "invalid speed arg", input: `\speed fast`},
		{name: "out of range speed", input: `\speed 99`},
		{name: "unkeyable message", input: `\1 CQ %$#`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := state.New()
			keyer := cwkeyer.New(st.Speed, testKey{})
			ui := &testUI{inputFieldText: tt.input}
			inputHandler := handler.InputHandler(keyer, ui, st)

			inputHandler(enterKey)
			if ui.InputText() != tt.input {
				t.Errorf("got input %q, want untouched %q", ui.InputText(), tt.input)
			}
			if ui.lastEventLevel() != tui.LevelError {
				t.Errorf("got event level %v, want %v", ui.lastEventLevel(), tui.LevelError)
			}
		})
	}
}

func TestUnmatchedKeyPassthrough(t *testing.T) {
	tests := []struct {
		name  string
		input string
		key   *tcell.EventKey
	}{
		{
			name:  "regular rune passes through",
			input: "",
			key:   tcell.NewEventKey(tcell.KeyRune, 'a', tcell.ModNone),
		},
		{
			name:  "non-enter key does not dispatch command",
			input: `\quit`,
			key:   tcell.NewEventKey(tcell.KeyRune, 'x', tcell.ModNone),
		},
		{
			name:  "unregistered special key passes through",
			input: "",
			key:   tcell.NewEventKey(tcell.KeyLeft, 0, tcell.ModNone),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := state.New()
			keyer := cwkeyer.New(st.Speed, testKey{})
			ui := &testUI{inputFieldText: tt.input}
			inputHandler := handler.InputHandler(keyer, ui, st)

			if got := inputHandler(tt.key); got != tt.key {
				t.Errorf("got %v, want %v", got, tt.key)
			}
			if ui.stopped {
				t.Error("non-enter key triggered quit command")
			}
			if len(ui.events) != 0 {
				t.Errorf("got events %v, want none", ui.events)
			}
		})
	}
}

func TestHotkeyErrorLogsError(t *testing.T) {
	st := state.New()
	st.Speed.Set(state.MaxWPM)
	keyer := cwkeyer.New(st.Speed, testKey{})
	ui := &testUI{}
	inputHandler := handler.InputHandler(keyer, ui, st)

	if got := inputHandler(upKey); got != nil {
		t.Errorf("hotkey returned %v, want nil", got)
	}
	if ui.lastEventLevel() != tui.LevelError {
		t.Errorf("got event level %v, want %v", ui.lastEventLevel(), tui.LevelError)
	}
}

func TestHelpOutputOrderAndAlignment(t *testing.T) {
	st := state.New()
	keyer := cwkeyer.New(st.Speed, testKey{})
	ui := &testUI{inputFieldText: `\help`}
	inputHandler := handler.InputHandler(keyer, ui, st)

	inputHandler(enterKey)
	if ui.lastEventLevel() != tui.LevelInfo {
		t.Errorf("got event level %v, want %v", ui.lastEventLevel(), tui.LevelInfo)
	}

	got := ui.lastEvent()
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
