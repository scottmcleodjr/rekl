package handler

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/scottmcleodjr/rekl/tui"
)

const messageHotkeyRunes = ")!@#$%^&*("

func registerMessages(r *registry) {
	r.addCommand(command{
		names:       []string{`\0`, `\1`, `\2`, `\3`, `\4`, `\5`, `\6`, `\7`, `\8`, `\9`},
		usage:       `\<0-9> <text>`,
		description: "Save message to slot 0-9 (empty to clear)",
		run:         handleMessageSetCommand,
	})

	r.addCommand(command{
		names:       []string{`\messages`},
		usage:       `\messages`,
		description: "Display all saved messages",
		run:         handleMessagesCommand,
	})

	r.addHotkey(hotkey{
		key:               tcell.KeyRune,
		runes:             messageHotkeyRunes,
		requireEmptyInput: true,
		usage:             "Shift+<0-9>",
		description:       "Send message from slot 0-9",
		run:               handleMessageSendHotkey,
	})
}

func handleMessageSetCommand(env *environment, name, arg string) error {
	position, err := strconv.Atoi(strings.TrimPrefix(name, `\`))
	if err != nil {
		return err
	}

	message, err := env.state.Messages.SetAt(position, arg)
	if err != nil {
		return err
	}

	if message == "" {
		env.ui.WriteEvent(tui.LevelInfo, fmt.Sprintf("Cleared message %d.", position))
		return nil
	}

	env.ui.WriteEvent(tui.LevelInfo, fmt.Sprintf("Saved message %d: %s", position, message))
	return nil
}

func handleMessagesCommand(env *environment, _ string, _ string) error {
	var sb strings.Builder
	messages := env.state.Messages.All()
	sb.WriteString("Messages:\n")
	for i := 1; i <= len(messages); i++ {
		position := i % len(messages) // Put 0 last like on a keyboard
		fmt.Fprintf(&sb, "    %d: %s", position, messages[position])

		// Add a newline after all but the last line
		if position != 0 {
			sb.WriteByte('\n')
		}
	}
	env.ui.WriteEvent(tui.LevelInfo, sb.String())
	return nil
}

func handleMessageSendHotkey(env *environment, capture *tcell.EventKey) error {
	position := strings.IndexRune(messageHotkeyRunes, capture.Rune())
	message, err := env.state.Messages.At(position)
	if err != nil {
		return err
	}
	if message == "" {
		return fmt.Errorf("message slot %d is empty", position)
	}

	if err := env.keyer.QueueMessage(message); err != nil {
		return err
	}

	env.ui.WriteEvent(tui.LevelInfo, fmt.Sprintf("Sending: %s", message))
	return nil
}
