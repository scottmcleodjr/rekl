package handler

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/scottmcleodjr/rekl/tui"
)

func registerSystem(r *registry) {
	r.addCommand(command{
		names:       []string{`\help`},
		usage:       `\help`,
		description: "Display this help text",
		run:         handleHelpCommand(r),
	})

	r.addCommand(command{
		names:       []string{`\clear`},
		usage:       `\clear`,
		description: "Clear the event view",
		run:         handleClearCommand,
	})

	r.addCommand(command{
		names:       []string{`\quit`},
		usage:       `\quit`,
		description: "Exit the program",
		run:         handleQuitCommand,
	})

	r.addHotkey(hotkey{
		key:         tcell.KeyESC,
		usage:       "ESC",
		description: "Stop sending CW immediately",
		run:         handleStopCWHotkey,
	})
}

func handleHelpCommand(r *registry) func(env *environment, _ string, _ string) error {
	return func(env *environment, _ string, _ string) error {
		width := 12
		for _, cmd := range r.commands {
			if len(cmd.usage) > width {
				width = len(cmd.usage)
			}
		}
		for _, hk := range r.hotkeys {
			if len(hk.usage) > width {
				width = len(hk.usage)
			}
		}

		var sb strings.Builder
		sb.WriteString("\n  Commands:\n")
		for _, cmd := range r.commands {
			fmt.Fprintf(&sb, "    %-*s - %s\n", width, cmd.usage, cmd.description)
		}

		sb.WriteString("\n  Hotkeys:\n")
		for i, hk := range r.hotkeys {
			fmt.Fprintf(&sb, "    %-*s - %s", width, hk.usage, hk.description)
			if i < len(r.hotkeys)-1 {
				sb.WriteByte('\n')
			}
		}

		env.ui.WriteEvent(tui.LevelInfo, sb.String())
		return nil
	}
}

func handleClearCommand(env *environment, _ string, _ string) error {
	env.ui.ClearEvents()
	return nil
}

func handleQuitCommand(env *environment, _ string, _ string) error {
	env.ui.StopApp()
	return nil
}

func handleStopCWHotkey(env *environment, _ *tcell.EventKey) error {
	env.keyer.DrainSendQueue()
	env.ui.WriteEvent(tui.LevelInfo, "All messages stopped.")
	return nil
}
