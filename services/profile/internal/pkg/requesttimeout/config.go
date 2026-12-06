package requesttimeout

import "time"

type Config struct {
	DefaultTimeout time.Duration   `yaml:"default_timeout"`
	Handlers       []HandlerConfig `yaml:"handlers"`
}

type HandlerConfig struct {
	Method  string        `yaml:"method"`
	Timeout time.Duration `yaml:"timeout"`
	Enabled bool          `yaml:"enabled"`
}
