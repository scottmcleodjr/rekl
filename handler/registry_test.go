package handler

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestRegistryInvariants(t *testing.T) {
	reg := newRegistry()

	seenCommands := make(map[string]bool)
	for i, cmd := range reg.commands {
		if len(cmd.names) == 0 {
			t.Errorf("command[%d] has no names", i)
		}
		for _, name := range cmd.names {
			if !strings.HasPrefix(name, `\`) {
				t.Errorf("command name %q missing leading backslash", name)
			}
			if name != strings.ToLower(name) {
				t.Errorf("command name %q must be lowercase", name)
			}
			if seenCommands[name] {
				t.Errorf("duplicate command name %q", name)
			}
			seenCommands[name] = true
		}
		if cmd.usage == "" {
			t.Errorf("command %v missing usage", cmd.names)
		}
		if cmd.description == "" {
			t.Errorf("command %v missing description", cmd.names)
		}
		if cmd.run == nil {
			t.Errorf("command %v has nil run func", cmd.names)
		}
	}

	seenKeys := make(map[tcell.Key]bool)
	seenRunes := make(map[rune]bool)
	for i, hk := range reg.hotkeys {
		if hk.key == tcell.KeyRune {
			if hk.runes == "" {
				t.Errorf("hotkey[%d] uses KeyRune with empty runes", i)
			}
			for _, r := range hk.runes {
				if seenRunes[r] {
					t.Errorf("duplicate hotkey rune %q", r)
				}
				seenRunes[r] = true
			}
		} else {
			if seenKeys[hk.key] {
				t.Errorf("duplicate hotkey key %v", hk.key)
			}
			seenKeys[hk.key] = true
		}
		if hk.usage == "" {
			t.Errorf("hotkey[%d] missing usage", i)
		}
		if hk.description == "" {
			t.Errorf("hotkey[%d] missing description", i)
		}
		if hk.run == nil {
			t.Errorf("hotkey[%d] has nil run func", i)
		}
	}
}
