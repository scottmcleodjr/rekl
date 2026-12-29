package handler

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/scottmcleodjr/rekl/tui"
)

func registerSpeed(r *registry) {
	r.addCommand(command{
		names:       []string{`\speed`},
		usage:       `\speed <wpm>`,
		description: "Display CW speed, or set to <wpm> WPM",
		run:         handleSpeedCommand,
	})

	r.addHotkey(hotkey{
		key:         tcell.KeyUp,
		usage:       "Up Arrow",
		description: "Increment speed by 1 WPM",
		run:         handleSpeedIncrement,
	})

	r.addHotkey(hotkey{
		key:         tcell.KeyDown,
		usage:       "Down Arrow",
		description: "Decrement speed by 1 WPM",
		run:         handleSpeedDecrement,
	})
}

func handleSpeedCommand(env *environment, _ string, arg string) error {
	arg = strings.TrimSpace(arg)
	if arg != "" {
		newSpeed, err := strconv.Atoi(arg)
		if err != nil {
			return fmt.Errorf("unable to parse speed argument: %q", arg)
		}
		if err := env.state.Speed.Set(newSpeed); err != nil {
			return err
		}
	}

	env.ui.WriteEvent(tui.LevelInfo, fmt.Sprintf("The CW speed is %d WPM.", env.state.Speed.WPM()))
	return nil
}

func handleSpeedIncrement(env *environment, _ *tcell.EventKey) error {
	if err := env.state.Speed.Increment(); err != nil {
		return err
	}
	env.ui.WriteEvent(tui.LevelInfo, fmt.Sprintf("The CW speed is %d WPM.", env.state.Speed.WPM()))
	return nil
}

func handleSpeedDecrement(env *environment, _ *tcell.EventKey) error {
	if err := env.state.Speed.Decrement(); err != nil {
		return err
	}
	env.ui.WriteEvent(tui.LevelInfo, fmt.Sprintf("The CW speed is %d WPM.", env.state.Speed.WPM()))
	return nil
}
