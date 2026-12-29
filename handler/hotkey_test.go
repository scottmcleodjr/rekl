package handler_test

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/scottmcleodjr/cwkeyer"
	"github.com/scottmcleodjr/rekl/handler"
	"github.com/scottmcleodjr/rekl/state"
)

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
