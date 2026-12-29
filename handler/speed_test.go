package handler_test

import (
	"fmt"
	"testing"

	"github.com/scottmcleodjr/cwkeyer"
	"github.com/scottmcleodjr/rekl/handler"
	"github.com/scottmcleodjr/rekl/state"
	"github.com/scottmcleodjr/rekl/tui"
)

func TestSpeedCommand(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantWPM   int
		wantInput string
		wantEvent string
	}{
		{
			name:      "display current speed",
			input:     `\speed`,
			wantWPM:   state.InitialWPM,
			wantInput: "",
			wantEvent: fmt.Sprintf("The CW speed is %d WPM.", state.InitialWPM),
		},
		{
			name:      "whitespace-only arg displays current speed",
			input:     `\speed   `,
			wantWPM:   state.InitialWPM,
			wantInput: "",
			wantEvent: fmt.Sprintf("The CW speed is %d WPM.", state.InitialWPM),
		},
		{
			name:      "set valid speed",
			input:     `\speed 30`,
			wantWPM:   30,
			wantInput: "",
			wantEvent: "The CW speed is 30 WPM.",
		},
		{
			name:      "set valid speed with extra whitespace",
			input:     `\speed  30 `,
			wantWPM:   30,
			wantInput: "",
			wantEvent: "The CW speed is 30 WPM.",
		},
		{
			name:      "below minimum leaves input untouched",
			input:     `\speed 1`,
			wantWPM:   state.InitialWPM,
			wantInput: `\speed 1`,
		},
		{
			name:      "above maximum leaves input untouched",
			input:     `\speed 99`,
			wantWPM:   state.InitialWPM,
			wantInput: `\speed 99`,
		},
		{
			name:      "non-numeric leaves input untouched",
			input:     `\speed fast`,
			wantWPM:   state.InitialWPM,
			wantInput: `\speed fast`,
			wantEvent: `unable to parse speed argument: "fast"`,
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
			if ui.InputText() != tt.wantInput {
				t.Errorf("got input %q, want %q", ui.InputText(), tt.wantInput)
			}
			if tt.wantEvent != "" && ui.lastEvent(t) != tt.wantEvent {
				t.Errorf("got event %q, want %q", ui.lastEvent(t), tt.wantEvent)
			}
		})
	}
}

func TestSpeedIncrement(t *testing.T) {
	st := state.New()
	keyer := cwkeyer.New(st.Speed, testKey{})
	ui := &testUI{}
	inputHandler := handler.InputHandler(keyer, ui, st)

	// Increase speed from initial speed
	if got := inputHandler(upKey); got != nil {
		t.Errorf("hotkey returned %v, want nil", got)
	}
	if st.Speed.WPM() != state.InitialWPM+1 {
		t.Errorf("got %d, want %d when incrementing from state.InitialWPM", st.Speed.WPM(), state.InitialWPM+1)
	}

	// Does not increase from limit and logs only the error
	ui.ClearEvents()
	st.Speed.Set(state.MaxWPM)
	if got := inputHandler(upKey); got != nil {
		t.Errorf("hotkey returned %v, want nil", got)
	}
	if st.Speed.WPM() != state.MaxWPM {
		t.Errorf("got %d, want %d when incrementing from state.MaxWPM", st.Speed.WPM(), state.MaxWPM)
	}
	if len(ui.events) != 1 {
		t.Fatalf("got %d events (%v), want 1", len(ui.events), ui.events)
	}
	if ui.lastEventLevel(t) != tui.LevelError {
		t.Errorf("got event level %v, want %v", ui.lastEventLevel(t), tui.LevelError)
	}
}

func TestSpeedDecrement(t *testing.T) {
	st := state.New()
	keyer := cwkeyer.New(st.Speed, testKey{})
	ui := &testUI{}
	inputHandler := handler.InputHandler(keyer, ui, st)

	// Decrease speed from initial speed
	if got := inputHandler(downKey); got != nil {
		t.Errorf("hotkey returned %v, want nil", got)
	}
	if st.Speed.WPM() != state.InitialWPM-1 {
		t.Errorf("got %d, want %d when decrementing from state.InitialWPM", st.Speed.WPM(), state.InitialWPM-1)
	}

	// Does not decrease from limit and logs only the error
	ui.ClearEvents()
	st.Speed.Set(state.MinWPM)
	if got := inputHandler(downKey); got != nil {
		t.Errorf("hotkey returned %v, want nil", got)
	}
	if st.Speed.WPM() != state.MinWPM {
		t.Errorf("got %d, want %d when decrementing from state.MinWPM", st.Speed.WPM(), state.MinWPM)
	}
	if len(ui.events) != 1 {
		t.Fatalf("got %d events (%v), want 1", len(ui.events), ui.events)
	}
	if ui.lastEventLevel(t) != tui.LevelError {
		t.Errorf("got event level %v, want %v", ui.lastEventLevel(t), tui.LevelError)
	}
}
