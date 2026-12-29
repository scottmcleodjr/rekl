package handler_test

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/scottmcleodjr/cwkeyer"
	"github.com/scottmcleodjr/rekl/handler"
	"github.com/scottmcleodjr/rekl/state"
	"github.com/scottmcleodjr/rekl/tui"
)

func TestMessageSetCommand(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		wantPosition int
		wantMessage  string
		wantInput    string
		wantEvent    string
	}{
		{
			name:         "formats and saves message",
			input:        `\1 cq de k3gds`,
			wantPosition: 1,
			wantMessage:  "CQ DE K3GDS",
			wantInput:    "",
			wantEvent:    "Saved message 1: CQ DE K3GDS",
		},
		{
			name:         "invalid chars leave input untouched",
			input:        `\2 CQ CQ %$#`,
			wantPosition: 2,
			wantMessage:  "",
			wantInput:    `\2 CQ CQ %$#`,
		},
		{
			name:         "empty with space",
			input:        `\3 `,
			wantPosition: 3,
			wantMessage:  "",
			wantInput:    "",
			wantEvent:    "Cleared message 3.",
		},
		{
			name:         "empty without space",
			input:        `\4`,
			wantPosition: 4,
			wantMessage:  "",
			wantInput:    "",
			wantEvent:    "Cleared message 4.",
		},
		{
			name:         "slot 5",
			input:        `\5 TEST MESSAGE`,
			wantPosition: 5,
			wantMessage:  "TEST MESSAGE",
			wantInput:    "",
		},
		{
			name:         "slot 6",
			input:        `\6 TEST MESSAGE`,
			wantPosition: 6,
			wantMessage:  "TEST MESSAGE",
			wantInput:    "",
		},
		{
			name:         "slot 7",
			input:        `\7 TEST MESSAGE`,
			wantPosition: 7,
			wantMessage:  "TEST MESSAGE",
			wantInput:    "",
		},
		{
			name:         "slot 8",
			input:        `\8 TEST MESSAGE`,
			wantPosition: 8,
			wantMessage:  "TEST MESSAGE",
			wantInput:    "",
		},
		{
			name:         "slot 9",
			input:        `\9 TEST MESSAGE`,
			wantPosition: 9,
			wantMessage:  "TEST MESSAGE",
			wantInput:    "",
		},
		{
			name:         "slot 0",
			input:        `\0 TEST MESSAGE`,
			wantPosition: 0,
			wantMessage:  "TEST MESSAGE",
			wantInput:    "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := state.New()
			keyer := cwkeyer.New(st.Speed, testKey{})
			ui := &testUI{inputFieldText: tt.input}
			inputHandler := handler.InputHandler(keyer, ui, st)

			inputHandler(enterKey)
			message, _ := st.Messages.At(tt.wantPosition)
			if message != tt.wantMessage {
				t.Errorf("got %q, want %q for input %q", message, tt.wantMessage, tt.input)
			}
			if ui.InputText() != tt.wantInput {
				t.Errorf("got input %q, want %q", ui.InputText(), tt.wantInput)
			}
			if tt.wantEvent != "" && ui.lastEvent() != tt.wantEvent {
				t.Errorf("got event %q, want %q", ui.lastEvent(), tt.wantEvent)
			}
		})
	}
}

func TestMessagesCommand(t *testing.T) {
	st := state.New()
	keyer := cwkeyer.New(st.Speed, testKey{})
	ui := &testUI{inputFieldText: `\messages`}
	inputHandler := handler.InputHandler(keyer, ui, st)

	st.Messages.SetAt(5, "Message Text")

	inputHandler(enterKey)

	if ui.InputText() != "" {
		t.Errorf("got input %q, want empty string", ui.InputText())
	}

	got := ui.lastEvent()
	wantContains := []string{
		"Messages:",
		"5: MESSAGE TEXT",
	}

	for _, want := range wantContains {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q", want)
		}
	}
}

func TestMessageSendHotkey(t *testing.T) {
	tests := []struct {
		position int
		key      *tcell.EventKey
	}{
		{position: 1, key: message1Key},
		{position: 2, key: message2Key},
		{position: 3, key: message3Key},
		{position: 4, key: message4Key},
		{position: 5, key: message5Key},
		{position: 6, key: message6Key},
		{position: 7, key: message7Key},
		{position: 8, key: message8Key},
		{position: 9, key: message9Key},
		{position: 0, key: message0Key},
	}

	for _, tt := range tests {
		st := state.New()
		keyer := cwkeyer.New(st.Speed, testKey{})
		ui := &testUI{}
		inputHandler := handler.InputHandler(keyer, ui, st)

		st.Messages.SetAt(tt.position, "Test message")
		if got := inputHandler(tt.key); got != nil {
			t.Errorf("hotkey returned %v, want nil for position %d", got, tt.position)
		}
		if keyer.SendQueueIsEmpty() {
			t.Errorf("send queue empty after sending message at position %d", tt.position)
		}
		if want := "Sending: TEST MESSAGE"; ui.lastEvent() != want {
			t.Errorf("got event %q, want %q", ui.lastEvent(), want)
		}
	}
}

func TestMessageSendHotkeyIgnoredWithInput(t *testing.T) {
	st := state.New()
	keyer := cwkeyer.New(st.Speed, testKey{})
	ui := &testUI{inputFieldText: "CQ"}
	inputHandler := handler.InputHandler(keyer, ui, st)

	st.Messages.SetAt(1, "Test message")
	if got := inputHandler(message1Key); got != message1Key {
		t.Errorf("hotkey with non-empty input returned %v, want %v", got, message1Key)
	}
	if !keyer.SendQueueIsEmpty() {
		t.Error("send queue not empty when input field is non-empty")
	}
}

func TestMessageSendHotkeyEmptySlot(t *testing.T) {
	st := state.New()
	keyer := cwkeyer.New(st.Speed, testKey{})
	ui := &testUI{}
	inputHandler := handler.InputHandler(keyer, ui, st)

	if got := inputHandler(message1Key); got != nil {
		t.Errorf("hotkey returned %v, want nil", got)
	}
	if !keyer.SendQueueIsEmpty() {
		t.Error("send queue not empty for empty message slot")
	}
	if ui.lastEventLevel() != tui.LevelError {
		t.Errorf("got event level %v, want %v", ui.lastEventLevel(), tui.LevelError)
	}
	if want := "message slot 1 is empty"; ui.lastEvent() != want {
		t.Errorf("got event %q, want %q", ui.lastEvent(), want)
	}
}
