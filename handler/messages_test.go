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
			if tt.wantEvent != "" && ui.lastEvent(t) != tt.wantEvent {
				t.Errorf("got event %q, want %q", ui.lastEvent(t), tt.wantEvent)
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

	got := ui.lastEvent(t)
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
	slots := []struct {
		position int
		r        rune
	}{
		{position: 1, r: '!'},
		{position: 2, r: '@'},
		{position: 3, r: '#'},
		{position: 4, r: '$'},
		{position: 5, r: '%'},
		{position: 6, r: '^'},
		{position: 7, r: '&'},
		{position: 8, r: '*'},
		{position: 9, r: '('},
		{position: 0, r: ')'},
	}

	mods := []struct {
		name string
		mod  tcell.ModMask
	}{
		{name: "ModNone", mod: tcell.ModNone},
		{name: "ModShift", mod: tcell.ModShift},
	}

	for _, slot := range slots {
		for _, m := range mods {
			t.Run(fmt.Sprintf("slot_%d_%s", slot.position, m.name), func(t *testing.T) {
				st := state.New()
				keyer := cwkeyer.New(st.Speed, testKey{})
				ui := &testUI{}
				inputHandler := handler.InputHandler(keyer, ui, st)

				st.Messages.SetAt(slot.position, "Test message")
				key := tcell.NewEventKey(tcell.KeyRune, slot.r, m.mod)
				if got := inputHandler(key); got != nil {
					t.Errorf("hotkey returned %v, want nil", got)
				}
				if keyer.SendQueueIsEmpty() {
					t.Error("send queue empty after sending message")
				}
				if want := "Sending: TEST MESSAGE"; ui.lastEvent(t) != want {
					t.Errorf("got event %q, want %q", ui.lastEvent(t), want)
				}
			})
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
	if ui.lastEventLevel(t) != tui.LevelError {
		t.Errorf("got event level %v, want %v", ui.lastEventLevel(t), tui.LevelError)
	}
	if want := "message slot 1 is empty"; ui.lastEvent(t) != want {
		t.Errorf("got event %q, want %q", ui.lastEvent(t), want)
	}
}
