package state

// State holds current runtime state for the REKL application.
type State struct {
	Speed    *Speed
	Messages *Messages
}

// New returns a new State.
func New() *State {
	return &State{
		Speed:    NewSpeed(),
		Messages: NewMessages(),
	}
}
