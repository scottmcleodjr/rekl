package handler

import (
	"fmt"
	"slices"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/scottmcleodjr/cwkeyer"
	"github.com/scottmcleodjr/rekl/state"
	"github.com/scottmcleodjr/rekl/tui"
)

// UserInterface is an interface of the TUI methods used by InputHandler.
type UserInterface interface {
	WriteEvent(level tui.Level, message string)
	ClearEvents()
	InputText() string
	ClearInputText()
	StopApp()
}

type environment struct {
	keyer *cwkeyer.Keyer
	ui    UserInterface
	state *state.State
}

type command struct {
	names       []string
	usage       string
	description string
	run         func(env *environment, name, arg string) error
}

type hotkey struct {
	key               tcell.Key
	runes             string
	requireEmptyInput bool
	usage             string
	description       string
	run               func(env *environment, capture *tcell.EventKey) error
}

type registry struct {
	commands []command
	hotkeys  []hotkey
}

func newRegistry() *registry {
	r := &registry{}
	registerSpeed(r)
	registerMessages(r)
	registerSystem(r)
	return r
}

func (r *registry) addCommand(cmd command) {
	r.commands = append(r.commands, cmd)
}

func (r *registry) addHotkey(hk hotkey) {
	r.hotkeys = append(r.hotkeys, hk)
}

func (r *registry) dispatchHotkey(capture *tcell.EventKey, env *environment) bool {
	for _, hk := range r.hotkeys {
		if hk.key != capture.Key() {
			continue
		}
		if hk.key == tcell.KeyRune && !strings.ContainsRune(hk.runes, capture.Rune()) {
			continue
		}
		if hk.requireEmptyInput && env.ui.InputText() != "" {
			continue
		}
		if err := hk.run(env, capture); err != nil {
			env.ui.WriteEvent(tui.LevelError, err.Error())
		}
		return true
	}
	return false
}

func (r *registry) dispatchCommand(capture *tcell.EventKey, env *environment) bool {
	if capture.Key() != tcell.KeyEnter || !strings.HasPrefix(env.ui.InputText(), "\\") {
		return false
	}

	name, arg, _ := strings.Cut(env.ui.InputText(), " ")
	name = strings.ToLower(name)
	for _, cmd := range r.commands {
		if !slices.Contains(cmd.names, name) {
			continue
		}
		if err := cmd.run(env, name, arg); err != nil {
			env.ui.WriteEvent(tui.LevelError, err.Error())
			return true
		}
		env.ui.ClearInputText()
		return true
	}

	env.ui.WriteEvent(tui.LevelError, fmt.Sprintf("unknown command: %s", name))
	return true
}

// InputHandler processes user input to the TUI.  InputHandler accepts a Keyer, TUI,
// and State and returns a function to use as the TUI input field capture function.
func InputHandler(keyer *cwkeyer.Keyer, ui UserInterface, st *state.State) func(*tcell.EventKey) *tcell.EventKey {
	env := &environment{
		keyer: keyer,
		ui:    ui,
		state: st,
	}
	reg := newRegistry()

	return func(capture *tcell.EventKey) *tcell.EventKey {
		if reg.dispatchHotkey(capture, env) {
			return nil // Don't return the capture for hotkeys
		}

		if reg.dispatchCommand(capture, env) {
			return capture
		}

		if capture.Key() == tcell.KeyEnter {
			message := strings.ToUpper(strings.TrimSpace(env.ui.InputText()))
			if message == "" {
				env.ui.ClearInputText()
				return capture
			}
			err := env.keyer.QueueMessage(message)
			if err != nil {
				env.ui.WriteEvent(tui.LevelError, err.Error())
				return capture
			}
			env.ui.WriteEvent(tui.LevelInfo, fmt.Sprintf("Sending: %s", message))
			env.ui.ClearInputText()
		}

		return capture
	}
}
