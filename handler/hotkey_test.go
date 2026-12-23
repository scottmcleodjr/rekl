package handler_test

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/scottmcleodjr/cwkeyer"
	"github.com/scottmcleodjr/rekl/handler"
	"github.com/scottmcleodjr/rekl/state"
)

func TestSpeedIncrement(t *testing.T) {
	st := state.New()
	keyer := cwkeyer.New(st.Speed, testKey{})
	ui := &testUI{}
	inputHandler := handler.InputHandler(keyer, ui, st)

	// Increase speed from initial speed
	inputHandler(upKey)
	if st.Speed.WPM() != state.InitialWPM+1 {
		t.Errorf("got %d, want %d when incrementing from state.InitialWPM", st.Speed.WPM(), state.InitialWPM+1)
	}

	// Does not increase from limit
	st.Speed.Set(state.MaxWPM)
	inputHandler(upKey)
	if st.Speed.WPM() != state.MaxWPM {
		t.Errorf("got %d, want %d when incrementing from state.MaxWPM", st.Speed.WPM(), state.MaxWPM)
	}
}

func TestSpeedDecrement(t *testing.T) {
	st := state.New()
	keyer := cwkeyer.New(st.Speed, testKey{})
	ui := &testUI{}
	inputHandler := handler.InputHandler(keyer, ui, st)

	// Decrease speed from initial speed
	inputHandler(downKey)
	if st.Speed.WPM() != state.InitialWPM-1 {
		t.Errorf("got %d, want %d when decrementing from state.InitialWPM", st.Speed.WPM(), state.InitialWPM-1)
	}

	// Does not decrease from limit
	st.Speed.Set(state.MinWPM)
	inputHandler(downKey)
	if st.Speed.WPM() != state.MinWPM {
		t.Errorf("got %d, want %d when decrementing from state.MinWPM", st.Speed.WPM(), state.MinWPM)
	}
}

func TestStopCW(t *testing.T) {
	st := state.New()
	keyer := cwkeyer.New(st.Speed, testKey{})
	ui := &testUI{}
	inputHandler := handler.InputHandler(keyer, ui, st)

	keyer.QueueMessage("Test message")
	inputHandler(escKey)
	if !keyer.SendQueueIsEmpty() {
		t.Error("send queue not empty after stop hotkey")
	}

}

func TestMessageSend(t *testing.T) {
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

	for _, test := range tests {
		st := state.New()
		keyer := cwkeyer.New(st.Speed, testKey{})
		ui := &testUI{}
		inputHandler := handler.InputHandler(keyer, ui, st)

		st.Messages.SetAt(test.position, "Test message")
		inputHandler(test.key)
		if keyer.SendQueueIsEmpty() {
			t.Errorf("send queue empty after sending message at position %d", test.position)
		}
	}
}
