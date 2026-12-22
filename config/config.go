package config

const (
	WelcomeText = `[::b]Welcome to the K3GDS REKL[::-]

[::i]Written by Scott K3GDS
v0.2.2[::-]

Enter "\help" for a list of supported commands.

`
)

// Config holds current configuration state for the REKL application.
type Config struct {
	Speed    *Speed
	Messages *Messages
}

// New returns a new Config.
func New() *Config {
	return &Config{
		Speed:    NewSpeed(),
		Messages: NewMessages(),
	}
}
