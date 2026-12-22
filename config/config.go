package config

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
