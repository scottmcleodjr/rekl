package handler_test

import (
	"testing"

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
